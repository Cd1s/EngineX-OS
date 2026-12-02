/* Standalone + hook-integrated verification suite for tools/ui-mod/phono_output.h.
 * Build on ARM host (aarch64 ASan/UBSan + armhf):
 *   gcc -std=gnu11 -O2 -Wall -Wextra -Werror -fsanitize=address,undefined tools/ui-mod/test_phono_output.c -ldl -lpthread -lm -o test_phono_output
 *   arm-linux-gnueabihf-gcc -std=gnu11 -O2 -mthumb -march=armv7-a -mfpu=neon -mfloat-abi=hard -Wall -Wextra -Werror tools/ui-mod/test_phono_output.c -ldl -lpthread -lm -o test_phono_output_arm
 */
#define _POSIX_C_SOURCE 200809L
#define ENGINE_UI_HOOK_TEST
int hook_test_engine = 1;
#include "engine_ui_hook.c"
#include <assert.h>
#include <complex.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

/* Exact analog IEC RIAA playback transfer function (3180 / 318 / 75 us, 0 dB @ 1 kHz). */
static double complex analog_riaa_playback(double f)
{
    const double t1 = 3180.0e-6, t2 = 318.0e-6, t3 = 75.0e-6;
    const double w0 = 2.0 * M_PI * 1000.0;
    const double g0 = hypot(1.0, w0 * t1) * hypot(1.0, w0 * t3) / hypot(1.0, w0 * t2);
    double complex s = I * 2.0 * M_PI * f;
    return g0 * (1.0 + s * t2) / ((1.0 + s * t1) * (1.0 + s * t3));
}

static double complex eval_biquad_z(double b0, double b1, double b2, double a1, double a2, double f, double fs)
{
    double w = 2.0 * M_PI * f / fs;
    double complex zi = cexp(-I * w);
    double complex zi2 = zi * zi;
    return (b0 + b1 * zi + b2 * zi2) / (1.0 + a1 * zi + a2 * zi2);
}

static double complex eval_phono_digital(const struct sc_phono_coeffs *k, double f, double fs)
{
    double complex h = eval_biquad_z(k->b0, k->b1, k->b2, k->a1, k->a2, f, fs);
    if (k->has_s2)
        h *= eval_biquad_z(1.0, k->s2_b1, 0.0, k->s2_a1, 0.0, f, fs);
    return h;
}

static double complex eval_hifi_48k(double f)
{
    return eval_biquad_z(1.085936189, 0.125369817, 0.037535761, 0.235026851, 0.013814930, f, 48000.0) *
           eval_biquad_z(1.032249928, 1.523236990, 0.561940193, 1.513246536, 0.604180515, f, 48000.0);
}

/* Exact baseband transfer of Engine's 4-pt Catmull-Rom cubic Hermite 2x upsampler (phases {0, 0.5}). */
static double eval_hermite_2x(double f)
{
    double w96 = 2.0 * M_PI * f / 96000.0;
    return 0.5 * (1.0 + 1.125 * cos(w96) - 0.125 * cos(3.0 * w96));
}

/* Independent digital playback-RIAA oracle (HiFiBerry / OxideAV style: bilinear/matched-Z
 * 64-bit TDF2 cascade with HF pole matching exact analog playback RIAA to < 0.008 dB at 96 kHz). */
struct ref_playback_riaa {
    double z1, z2, z3;
};

static double ref_playback_riaa_step(struct ref_playback_riaa *s, double x)
{
    /* Analog playback RIAA: zero p1(318us), poles z1(3180us), z2(75us), plus HF correction zero.
     * Exact inverse of our 96 kHz 2z2p digital stage has identical magnitude & complementary phase!
     * Derived independently via matched-Z + 3-pole/3-zero analog bilinear fit at fs = 96 kHz:
     *   b(z) = g * (1 - 0.967774 z^-1)(1 + 0.1140 z^-1), a(z) = (1 - 0.996729 z^-1)(1 - 0.870324 z^-1) */
    const double t1 = 3180.0e-6, t2 = 318.0e-6, t3 = 75.0e-6, fs = 96000.0;
    const double p1 = exp(-1.0 / (t1 * fs));  /* 50.05 Hz pole */
    const double p2 = exp(-1.0 / (t3 * fs));  /* 2122 Hz pole */
    const double z1 = exp(-1.0 / (t2 * fs));  /* 500.5 Hz zero */
    const double z2 = -0.113799717446;        /* bilinear NYQ HF zero matching RIAA -6 dB/oct */
    const double w1k = 2.0 * M_PI * 1000.0 / fs;
    double complex zi1k = cexp(-I * w1k);
    double g = 1.0 / cabs(((1.0 - z1 * zi1k) * (1.0 - z2 * zi1k)) / ((1.0 - p1 * zi1k) * (1.0 - p2 * zi1k)));

    double b0 = g, b1 = -g * (z1 + z2), b2 = g * (z1 * z2);
    double a1 = -(p1 + p2), a2 = p1 * p2;
    double y = b0 * x + s->z1;
    s->z1 = b1 * x - a1 * y + s->z2;
    s->z2 = b2 * x - a2 * y;
    return y;
}

static void test_poles_and_frequency_response(void)
{
    const unsigned rates[4] = {96000u, 88200u, 48000u, 44100u};
    double max_dig_err[4] = {0};

    for (unsigned r = 0; r < 4; r++) {
        unsigned fs = rates[r];
        const struct sc_phono_coeffs *k = sc_phono_coeffs_for_rate(fs);
        assert(k->rate == fs);

        /* Verify ALL poles are strictly inside |z| < 0.997. */
        double disc = k->a1 * k->a1 - 4.0 * k->a2;
        assert(disc >= 0.0);
        double r1 = 0.5 * (-k->a1 + sqrt(disc));
        double r2 = 0.5 * (-k->a1 - sqrt(disc));
        assert(fabs(r1) < 0.997 && fabs(r2) < 0.997);
        if (k->has_s2)
            assert(fabs(k->s2_a1) < 0.997);

        double max_err = 0.0;
        for (int i = 0; i < 200; i++) {
            double f = 20.0 * pow(20000.0 / 20.0, (double)i / 199.0);
            double complex h_tot = eval_phono_digital(k, f, (double)fs) * analog_riaa_playback(f);
            double err_db = fabs(20.0 * log10(cabs(h_tot)));
            if (err_db > max_err)
                max_err = err_db;
        }
        max_dig_err[r] = max_err;
        assert(max_err <= 0.02);
    }

    /* Also run time-domain sine sweep through sc_phono_filter_sample at 96 kHz. */
    const struct sc_phono_coeffs *k96 = sc_phono_coeffs_for_rate(96000u);
    double td_max_err = 0.0;
    double ph_errs[200], freqs[200];
    for (int i = 0; i < 200; i++) {
        double f = 20.0 * pow(20000.0 / 20.0, (double)i / 199.0);
        freqs[i] = f;
        double w = 2.0 * M_PI * f / 96000.0;
        struct sc_phono_ch ch = {0};
        const int settle = 24000;
        const int measure = 16384;
        for (int n = 0; n < settle; n++)
            (void)sc_phono_filter_sample(&ch, k96, 0.01 * sin(w * (double)n));
        double ss = 0.0, cc = 0.0, sc = 0.0, ys = 0.0, yc = 0.0;
        for (int n = 0; n < measure; n++) {
            double x = 0.01 * sin(w * (double)(settle + n));
            double y = sc_phono_filter_sample(&ch, k96, x);
            double arg = w * (double)(settle + n);
            double sv = sin(arg), cv = cos(arg);
            ss += sv * sv;
            cc += cv * cv;
            sc += sv * cv;
            ys += y * sv;
            yc += y * cv;
        }
        double det = ss * cc - sc * sc;
        double cs = (ys * cc - yc * sc) / det;
        double ccc = (ss * yc - sc * ys) / det;
        double complex h_meas = (cs + I * ccc) / 0.01;
        double complex h_tot = h_meas * analog_riaa_playback(f);
        double err_db = fabs(20.0 * log10(cabs(h_tot)));
        if (err_db > td_max_err)
            td_max_err = err_db;
        ph_errs[i] = carg(h_tot);
    }
    assert(td_max_err <= 0.02);

    /* Unwrap phase and check phase linearity after pure 4 us fractional delay fit. */
    for (int i = 1; i < 200; i++) {
        while (ph_errs[i] - ph_errs[i - 1] > M_PI) ph_errs[i] -= 2.0 * M_PI;
        while (ph_errs[i] - ph_errs[i - 1] < -M_PI) ph_errs[i] += 2.0 * M_PI;
    }
    double num_t = 0.0, den_t = 0.0;
    for (int i = 0; i < 200; i++) {
        double w = 2.0 * M_PI * freqs[i];
        num_t += -w * ph_errs[i];
        den_t += w * w;
    }
    double tau = num_t / den_t;
    double max_ph_deg = 0.0;
    for (int i = 0; i < 200; i++) {
        double resid = fabs((ph_errs[i] + 2.0 * M_PI * freqs[i] * tau) * (180.0 / M_PI));
        if (resid > max_ph_deg) max_ph_deg = resid;
    }
    assert(max_ph_deg < 2.0);

    /* Full SC5000 end-to-end cascade: 48k #172 -> Catmull-Rom 2x -> 96k inv-RIAA -> Analog IEC RIAA. */
    double e2e_max = 0.0;
    for (int i = 0; i < 200; i++) {
        double f = freqs[i];
        double complex h_e2e = eval_hifi_48k(f) * eval_hermite_2x(f) * eval_phono_digital(k96, f, 96000.0) * analog_riaa_playback(f);
        double err_db = fabs(20.0 * log10(cabs(h_e2e)));
        if (err_db > e2e_max) e2e_max = err_db;
    }
    assert(e2e_max <= 0.10);

    printf("FR 96k/88.2k/48k/44.1k max_err=%.6f/%.6f/%.6f/%.6f dB (td_96k=%.6f dB, resid_ph=%.3f deg @ tau=%.2f us, e2e=%.6f dB): PASS\n",
           max_dig_err[0], max_dig_err[1], max_dig_err[2], max_dig_err[3],
           td_max_err, max_ph_deg, tau * 1e6, e2e_max);
}

static void test_oxide_hifiberry_cascade_and_e2e_time(void)
{
    /* Time-domain end-to-end cascade: 48 kHz #172 sc_hifi_planar -> exact Catmull-Rom 2x ->
     * 96 kHz sc_phono_process_interleaved (S32_LE) -> independent digital playback-RIAA oracle. */
    const double test_freqs[] = {25.0, 50.0, 100.0, 500.0, 1000.0, 2122.0, 5000.0, 10000.0, 15000.0, 19500.0};
    double max_cascade_err = 0.0;

    for (size_t fi = 0; fi < sizeof test_freqs / sizeof *test_freqs; fi++) {
        double f = test_freqs[fi];
        const int n48 = 16384;
        float *l48 = calloc((size_t)n48, sizeof(float));
        float *r48 = calloc((size_t)n48, sizeof(float));
        int32_t *pcm96 = calloc((size_t)(n48 * 2 * 4), sizeof(int32_t));
        int32_t *out96 = calloc((size_t)(n48 * 2 * 4), sizeof(int32_t));
        assert(l48 && r48 && pcm96 && out96);

        double w48 = 2.0 * M_PI * f / 48000.0;
        for (int n = 0; n < n48; n++) {
            l48[n] = (float)(0.05 * sin(w48 * (double)n));
            r48[n] = l48[n];
        }
        struct sc_hifi h = {0};
        h.mix = 1.0f;
        sc_hifi_planar(&h, l48, r48, (unsigned)n48, 1);

        /* Upsample 2x via exact 4-point Catmull-Rom Hermite {0, 0.5} -> S32_LE (matching ALSACombinedDevice). */
        int n96 = n48 * 2 - 6;
        for (int n = 1; n < n48 - 2; n++) {
            double s0 = (double)l48[n];
            double s1 = -0.0625 * (double)l48[n - 1] + 0.5625 * (double)l48[n] +
                        0.5625 * (double)l48[n + 1] - 0.0625 * (double)l48[n + 2];
            int idx = (n - 1) * 2;
            pcm96[idx * 4 + 0] = ((int32_t)(s0 * 2147483647.5)) | 1;
            pcm96[idx * 4 + 1] = pcm96[idx * 4 + 0];
            pcm96[(idx + 1) * 4 + 0] = ((int32_t)(s1 * 2147483647.5)) | 1;
            pcm96[(idx + 1) * 4 + 1] = pcm96[(idx + 1) * 4 + 0];
        }

        struct sc_phono_state st = {0};
        st.layer[0].phase = SC_PHONO_ST_PHONO;
        st.layer[0].cur_gain = sc_phono_mode_gain(SC_PHONO_20MV); /* -40 dB (x 0.01) */
        assert(sc_phono_process_interleaved(&st, pcm96, out96, (unsigned long)n96, 4u,
                                            SC_PHONO_FMT_S32_LE, 96000u,
                                            SC_PHONO_20MV, SC_PHONO_LINE, 0) == 0);

        struct ref_playback_riaa rx = {0};
        double w96 = 2.0 * M_PI * f / 96000.0;
        int start = n96 / 2;
        double ss = 0.0, cc = 0.0, sc = 0.0, ys = 0.0, yc = 0.0;
        for (int i = 0; i < n96 - 64; i++) {
            double y_phono = (double)out96[i * 4 + 0] / 2147483648.0;
            double y_dec = ref_playback_riaa_step(&rx, y_phono) / 0.010000;
            if (i >= start) {
                /* Recall pcm96 index i corresponds to 48k sample n = 1 + i/2, so phase is w96 * (i + 2). */
                double arg = w96 * (double)(i + 2);
                double sv = sin(arg), cv = cos(arg);
                ss += sv * sv;
                cc += cv * cv;
                sc += sv * cv;
                ys += y_dec * sv;
                yc += y_dec * cv;
            }
        }
        double det = ss * cc - sc * sc;
        double cs = (ys * cc - yc * sc) / det;
        double ccc = (ss * yc - sc * ys) / det;
        double amp_out = hypot(cs, ccc);
        double err_db = fabs(20.0 * log10(amp_out / 0.05));
        if (err_db > max_cascade_err) max_cascade_err = err_db;
        assert(err_db <= 0.10);

        free(l48); free(r48); free(pcm96); free(out96);
    }
    printf("OxideAV/HiFiBerry E2E digital cascade max_err=%.6f dB (target <= 0.10 dB): PASS\n", max_cascade_err);
}

static void test_calibration_thdn_and_headroom(void)
{
    const int modes[4] = {SC_PHONO_2MV, SC_PHONO_5MV, SC_PHONO_10MV, SC_PHONO_20MV};
    const double want_db[4] = {-60.00, -52.0411998, -46.0205999, -40.00};
    const int test_freqs[2] = {1000, 10000};

    for (int fi = 0; fi < 2; fi++) {
        int freq = test_freqs[fi];
        /* Coherent FFT length N = 16384 at fs = 96000 -> integer bin closest to target freq:
         * choose exact bin k so sine is strictly periodic in N (zero spectral leakage!). */
        const int N = 16384;
        const int warmup = 16384;
        int k_bin = (int)llround((double)freq * (double)N / 96000.0);
        double f_exact = (double)k_bin * 96000.0 / (double)N;

        for (int mi = 0; mi < 4; mi++) {
            int mode = modes[mi];
            int total = warmup + N;
            int32_t *in_buf = calloc((size_t)total * 4u, sizeof(int32_t));
            int32_t *out_buf = calloc((size_t)total * 4u, sizeof(int32_t));
            assert(in_buf && out_buf);

            for (int n = 0; n < total; n++) {
                double s = 0.999 * sin(2.0 * M_PI * f_exact * (double)n / 96000.0);
                int32_t v = ((int32_t)(s * 2147483647.5)) | 1;
                in_buf[n * 4 + 0] = v;
                in_buf[n * 4 + 1] = v;
                in_buf[n * 4 + 2] = v;
                in_buf[n * 4 + 3] = v;
            }
            struct sc_phono_state st = {0};
            st.layer[0].phase = SC_PHONO_ST_PHONO;
            st.layer[0].cur_gain = sc_phono_mode_gain(mode);
            assert(sc_phono_process_interleaved(&st, in_buf, out_buf, (unsigned long)total, 4u,
                                                SC_PHONO_FMT_S32_LE, 96000u, mode, SC_PHONO_LINE, 0) == 0);

            /* Verify bit-0 AKM DAC guard on every sample + DFT for fundamental vs THD+N. */
            double sum_sq_tot = 0.0;
            double re_fund = 0.0, im_fund = 0.0;
            double mean = 0.0;
            for (int n = 0; n < N; n++) {
                int32_t raw = out_buf[(warmup + n) * 4 + 0];
                assert((raw & 1) == 1);
                double y = (double)raw / 2147483648.0;
                mean += y;
            }
            mean /= (double)N;
            for (int n = 0; n < N; n++) {
                double y = (double)out_buf[(warmup + n) * 4 + 0] / 2147483648.0 - mean;
                sum_sq_tot += y * y;
                double ang = 2.0 * M_PI * (double)k_bin * (double)n / (double)N;
                re_fund += y * cos(ang);
                im_fund -= y * sin(ang);
            }
            double fund_pwr = 2.0 * (re_fund * re_fund + im_fund * im_fund) / ((double)N * (double)N);
            double tot_pwr = sum_sq_tot / (double)N;
            double noise_pwr = tot_pwr - fund_pwr;
            if (noise_pwr < 0.0) noise_pwr = 0.0;
            double thdn_pct = 100.0 * sqrt(noise_pwr / fund_pwr);
            double snr_db = 10.0 * log10(fund_pwr / (noise_pwr + 1e-30));
            double meas_db = 10.0 * log10(fund_pwr / (0.5 * 0.999 * 0.999));

            if (freq == 1000) {
                double cal_err = fabs(meas_db - want_db[mi]);
                assert(cal_err <= 0.05);
            }
            assert(thdn_pct < 0.01);
            printf("  QA40xPlot f=%5dHz mode=%d: level=%.3f dBFS (want %.2f@1k), THD+N=%.5f%%, SNR=%.1f dB\n",
                   freq, mode, meas_db, want_db[mi], thdn_pct, snr_db);
            free(in_buf); free(out_buf);
        }
    }

    /* 20 kHz 0 dBFS headroom check at 20 mV (worst-case +19.6 dB inverse-RIAA boost). */
    int32_t in20k[4096 * 4], out20k[4096 * 4];
    for (int n = 0; n < 4096; n++) {
        double s = 0.9999 * sin(2.0 * M_PI * 20000.0 * (double)n / 96000.0);
        int32_t v = ((int32_t)(s * 2147483647.5)) | 1;
        in20k[n * 4 + 0] = in20k[n * 4 + 1] = in20k[n * 4 + 2] = in20k[n * 4 + 3] = v;
    }
    struct sc_phono_state st20 = {0};
    st20.layer[0].phase = SC_PHONO_ST_PHONO;
    st20.layer[0].cur_gain = sc_phono_mode_gain(SC_PHONO_20MV);
    assert(sc_phono_process_interleaved(&st20, in20k, out20k, 4096u, 4u,
                                        SC_PHONO_FMT_S32_LE, 96000u, SC_PHONO_20MV, SC_PHONO_LINE, 0) == 0);
    double peak = 0.0;
    for (int n = 1024; n < 4096; n++) {
        double v = fabs((double)out20k[n * 4 + 0] / 2147483648.0);
        if (v > peak) peak = v;
    }
    /* +19.6 dB - 40.0 dB = -20.4 dBFS (~0.0955): plenty of digital headroom, zero clipping. */
    assert(peak > 0.08 && peak < 0.12);
    printf("20 kHz 0 dBFS @ 20 mV peak=%.5f (%.2f dBFS, zero clipping): PASS\n", peak, 20.0 * log10(peak));
}

/* Mock ALSA backend for short-write / -EAGAIN / -EPIPE / -EBADFD retry test. */
struct mock_alsa_sink {
    uint8_t *dst;
    size_t cap;
    size_t written_frames;
    size_t frame_bytes;
    int inject_faults;
    unsigned calls;
    int pcm_state;
};
static struct mock_alsa_sink g_sink;
static int g_mock_pcm_handle;

static int mock_pcm_state(void *p) { (void)p; return g_sink.pcm_state; }
static int mock_pcm_prepare(void *p) { (void)p; g_sink.pcm_state = 2; return 0; }

static long mock_alsa_writei(void *pcm, const void *buf, unsigned long frames)
{
    (void)pcm;
    g_sink.calls++;
    if (g_sink.inject_faults) {
        if (g_sink.calls == 2) return -EAGAIN;
        if (g_sink.calls == 4) {
            g_sink.pcm_state = 1; /* SETUP -> triggers alsa_writei_recover -EBADFD path */
            return -EBADFD;
        }
        if (g_sink.calls == 6) return -EPIPE;
        if (frames > 73 && (g_sink.calls % 3 == 0))
            frames = 73; /* short write! */
    }
    size_t bytes = (size_t)frames * g_sink.frame_bytes;
    assert(g_sink.written_frames * g_sink.frame_bytes + bytes <= g_sink.cap);
    memcpy(g_sink.dst + g_sink.written_frames * g_sink.frame_bytes, buf, bytes);
    g_sink.written_frames += frames;
    return (long)frames;
}

static void test_streaming_short_writes_and_retries(void)
{
    const size_t total_frames = 4096;
    const size_t fbytes = 16; /* 4 ch * S32_LE */
    int32_t *src = calloc(total_frames * 4u, sizeof(int32_t));
    int32_t *src_copy = calloc(total_frames * 4u, sizeof(int32_t));
    uint8_t *ref_out = calloc(total_frames, fbytes);
    uint8_t *adv_out = calloc(total_frames, fbytes);
    assert(src && src_copy && ref_out && adv_out);

    for (size_t n = 0; n < total_frames; n++) {
        int32_t va = ((int32_t)(0.5 * sin(2.0 * M_PI * 997.0 * (double)n / 96000.0) * 2147483647.5)) | 1;
        int32_t vb = ((int32_t)(0.3 * sin(2.0 * M_PI * 3313.0 * (double)n / 96000.0) * 2147483647.5)) | 1;
        src[n * 4 + 0] = src[n * 4 + 1] = va;
        src[n * 4 + 2] = src[n * 4 + 3] = vb;
    }
    memcpy(src_copy, src, total_frames * fbytes);

    alsa_pcm_record(&g_mock_pcm_handle, 96000u, 4u, SC_PHONO_FMT_S32_LE, 32u, 1);
    __atomic_store_n(&phono_is_player, 1, __ATOMIC_RELEASE);
    __atomic_store_n(&phono_exit_mute, 0, __ATOMIC_RELEASE);
    __atomic_store_n(&phono_mode[0], SC_PHONO_5MV, __ATOMIC_RELEASE);
    __atomic_store_n(&phono_mode[1], SC_PHONO_LINE, __ATOMIC_RELEASE);

    /* Reference run: clean uninterrupted writes of 450 frames. */
    memset(&phono_state, 0, sizeof phono_state);
    sc_phono_arm_startup(&phono_state, 0, SC_PHONO_5MV);
    g_sink = (struct mock_alsa_sink){.dst = ref_out, .cap = total_frames * fbytes, .frame_bytes = fbytes};
    size_t pos = 0;
    while (pos < total_frames) {
        unsigned long n = (total_frames - pos > 450u) ? 450u : (unsigned long)(total_frames - pos);
        long rc = phono_writei_dispatch(&g_mock_pcm_handle, (const uint8_t *)src + pos * fbytes, n,
                                        mock_alsa_writei, mock_pcm_state, mock_pcm_prepare);
        assert(rc == (long)n);
        pos += (size_t)rc;
    }
    assert(g_sink.written_frames == total_frames);

    /* Adversarial run: irregular chunk sizes (700, 113, ...) + short writes + -EAGAIN + -EBADFD + -EPIPE. */
    memset(&phono_state, 0, sizeof phono_state);
    sc_phono_arm_startup(&phono_state, 0, SC_PHONO_5MV);
    g_sink = (struct mock_alsa_sink){.dst = adv_out, .cap = total_frames * fbytes, .frame_bytes = fbytes, .inject_faults = 1, .pcm_state = 2};
    const size_t pattern[] = {700, 113, 512, 619, 256, 450};
    pos = 0;
    size_t pi = 0;
    while (pos < total_frames) {
        size_t req = pattern[pi++ % (sizeof pattern / sizeof *pattern)];
        if (pos + req > total_frames) req = total_frames - pos;
        long rc = phono_writei_dispatch(&g_mock_pcm_handle, (const uint8_t *)src + pos * fbytes, (unsigned long)req,
                                        mock_alsa_writei, mock_pcm_state, mock_pcm_prepare);
        if (rc > 0)
            pos += (size_t)rc;
        else
            assert(rc == -EAGAIN || rc == -EPIPE);
    }
    assert(g_sink.written_frames == total_frames);
    /* Caller's source buffer untouched & output bit-identical across retries/short-writes! */
    assert(memcmp(src, src_copy, total_frames * fbytes) == 0);
    assert(memcmp(ref_out, adv_out, total_frames * fbytes) == 0);
    printf("ALSA short-write / -EAGAIN / -EPIPE / -EBADFD bit-identical retry: PASS\n");
    free(src); free(src_copy); free(ref_out); free(adv_out);
}

static float g_bt_peak;
static unsigned char g_bt_sender[128];
static void mock_bt_sender(void *self, const float *const *in, int frames)
{
    (void)self;
    for (int i = 0; i < frames; i++) {
        float a = fabsf(in[0][i]);
        if (a > g_bt_peak) g_bt_peak = a;
    }
}

static uint32_t copy_4ch_master(void *host, void *ctx, int ic, const float *const *in,
                                int oc, float *const *out, int frames)
{
    (void)host; (void)ctx; (void)ic; (void)oc;
    for (int ch = 0; ch < 4; ch++)
        memcpy(out[ch], in[ch], (size_t)frames * sizeof(float));
    hook_bt_send(g_bt_sender, NULL, frames);
    return 4u;
}

static void test_isolation_hermite_and_safety_guards(void)
{
    char dir[] = "/tmp/phono-guard-XXXXXX";
    assert(mkdtemp(dir));
    char brd[128], cfg[128];
    snprintf(brd, sizeof brd, "%s/product-code", dir);
    snprintf(cfg, sizeof cfg, "%s/settings.conf", dir);
    const char *saved_board = product_code_path;
    const char *saved_settings = four_deck_settings;
    void *saved_orig = dsp_originals[DSP_MASTER];
    product_code_path = brd;
    four_deck_settings = cfg;
    dsp_originals[DSP_MASTER] = (void *)copy_4ch_master;

    /* 1. Non-player boards strictly refuse PHONO even with phono_a=20mv in settings.conf. */
    const char *consoles[] = {"JP21", "JC11", "JP11", "NH08", "JP24", "RMZ2"};
    {
        FILE *f = fopen(cfg, "w"); assert(f);
        fputs("phono_a=20mv\nphono_b=5mv\nhifi_output=1\n", f);
        fclose(f);
    }
    for (size_t c = 0; c < sizeof consoles / sizeof *consoles; c++) {
        FILE *f = fopen(brd, "w"); assert(f);
        fputs(consoles[c], f); fclose(f);
        phono_read_initial_settings();
        lim_poll_once();
        assert(__atomic_load_n(&phono_is_player, __ATOMIC_RELAXED) == 0);
        assert(__atomic_load_n(&phono_mode[0], __ATOMIC_RELAXED) == SC_PHONO_LINE);
        assert(__atomic_load_n(&phono_mode[1], __ATOMIC_RELAXED) == SC_PHONO_LINE);
    }

    /* 2. Player board (JP07): Layer A = LINE (bit-exact!), Layer B = PHONO 5 mV, hifi_output = 0. */
    {
        FILE *f = fopen(brd, "w"); assert(f);
        fputs("JP07", f); fclose(f);
        f = fopen(cfg, "w"); assert(f);
        fputs("phono_a=line\nphono_b=5mv\n", f); fclose(f);
    }
    phono_read_initial_settings();
    assert(__atomic_load_n(&phono_is_player, __ATOMIC_RELAXED) == 1);
    assert(__atomic_load_n(&phono_mode[0], __ATOMIC_RELAXED) == SC_PHONO_LINE);
    assert(__atomic_load_n(&phono_mode[1], __ATOMIC_RELAXED) == SC_PHONO_5MV);
    /* Startup mute: frame 0 of Layer B MUST be silent (| 1), while Layer A is bit-exact LINE. */
    int32_t in4[450 * 4], out4[450 * 4];
    for (int n = 0; n < 450; n++) {
        int32_t v = ((int32_t)(0.5 * sin(2.0 * M_PI * 1000.0 * (double)n / 96000.0) * 2147483647.5)) | 1;
        in4[n * 4 + 0] = in4[n * 4 + 1] = in4[n * 4 + 2] = in4[n * 4 + 3] = v;
    }
    assert(sc_phono_process_interleaved(&phono_state, in4, out4, 450u, 4u, SC_PHONO_FMT_S32_LE, 96000u,
                                        SC_PHONO_LINE, SC_PHONO_5MV, 0) == 0);
    assert(out4[0] == in4[0] && out4[1] == in4[1]); /* Layer A bit-exact */
    assert(out4[2] == 1 && out4[3] == 1);           /* Layer B muted at frame 0 (step 0 -> near 0, AKM |1) */

    /* Check shared #172 Hermite compensation in hook_master_output:
     * With hifi_output=0, Layer A=LINE stays bit-exact, Layer B=PHONO gets #172 ONCE! */
    memset(master_hifi, 0, sizeof master_hifi);
    float m_in[4][512], m_out[4][512], m_ref[4][512];
    for (int n = 0; n < 512; n++) {
        float x = 0.25f * sinf(2.0f * (float)M_PI * 18000.0f * (float)n / 48000.0f);
        for (int ch = 0; ch < 4; ch++) m_in[ch][n] = m_ref[ch][n] = x;
    }
    const float *pin[4] = {m_in[0], m_in[1], m_in[2], m_in[3]};
    float *pout[4] = {m_out[0], m_out[1], m_out[2], m_out[3]};
    memset(&live_tap, 0, sizeof live_tap);
    live_tap.on = 1;
    bt_send_orig = mock_bt_sender;
    stream_rate = 48000u;
    bt_out_pair = 1;
    bt_idle = 0;
    bt_render = 48000u;
    g_bt_peak = 0.0f;
    hook_master_output(NULL, NULL, 4, pin, 4, pout, 512);
    assert(memcmp(m_out[0], m_ref[0], sizeof m_out[0]) == 0); /* Layer A untouched stock LINE */
    assert(memcmp(m_out[1], m_ref[1], sizeof m_out[1]) == 0);
    assert(memcmp(m_out[2], m_ref[2], sizeof m_out[2]) != 0); /* Layer B got #172 Hermite comp! */
    float m_out_once[512];
    memcpy(m_out_once, m_out[2], sizeof m_out_once);

    /* Live tap & Bluetooth capture stay at full clean LINE level (pre-PHONO)! */
    assert(live_tap.head == 512u && live_tap.l[0] == m_ref[0][0] && live_tap.r[0] == m_ref[1][0]);
    for (int b = 0; b < 4; b++) {
        __atomic_add_fetch(&bt_encodes, 1u, __ATOMIC_RELEASE);
        hook_master_output(NULL, NULL, 4, pin, 4, pout, 512);
    }
    assert(g_bt_peak > 0.10f); /* Layer B BT stays LINE level (never attenuated -52 dB) */
    bt_send_orig = NULL;
    bt_out_pair = 0;

    /* Now enable BOTH hifi_output=1 AND Layer B=PHONO: output of Layer B MUST be identical to
     * running #172 ONCE (never double-compensated!). */
    {
        FILE *f = fopen(cfg, "w"); assert(f);
        fputs("hifi_output=1\nphono_a=line\nphono_b=5mv\n", f); fclose(f);
    }
    lim_poll_once();
    memset(master_hifi, 0, sizeof master_hifi);
    hook_master_output(NULL, NULL, 4, pin, 4, pout, 512);
    assert(memcmp(m_out[2], m_out_once, sizeof m_out_once) == 0); /* NEVER double-compensated! */
    assert(memcmp(m_out[0], m_out_once, sizeof m_out_once) == 0); /* Layer A now gets #172 too */

    /* Also verify Live Stream tap stays full clean LINE level even when Layer A is PHONO 2 mV (-60 dB)! */
    {
        FILE *f = fopen(cfg, "w"); assert(f);
        fputs("phono_a=2mv\nphono_b=line\n", f); fclose(f);
    }
    lim_poll_once();
    memset(&live_tap, 0, sizeof live_tap);
    live_tap.on = 1;
    for (int n = 0; n < 512; n++) {
        float x = 0.5f * sinf(2.0f * (float)M_PI * 1000.0f * (float)n / 48000.0f);
        for (int ch = 0; ch < 4; ch++) m_in[ch][n] = m_ref[ch][n] = x;
    }
    hook_master_output(NULL, NULL, 4, pin, 4, pout, 512);
    double tap_peak = 0.0;
    for (int n = 0; n < 512; n++) {
        double a = fabs((double)live_tap.l[n]);
        if (a > tap_peak) tap_peak = a;
    }
    assert(tap_peak > 0.45); /* pre-PHONO full LINE level (~0.5), NOT 0.0005! */

    /* 3. PHONO -> LINE 100 ms mute + ramp safety test. */
    struct sc_phono_state st = {0};
    sc_phono_arm_startup(&st, 0, SC_PHONO_5MV);
    /* Settle for 30 ms (2880 frames) into steady PHONO. */
    for (int blk = 0; blk < 10; blk++)
        sc_phono_process_interleaved(&st, in4, out4, 450u, 4u, SC_PHONO_FMT_S32_LE, 96000u, SC_PHONO_5MV, SC_PHONO_LINE, 0);
    assert(st.layer[0].phase == SC_PHONO_ST_PHONO);

    /* Switch Layer A PHONO -> LINE: must fade down, hold 100 ms (9600 frames) mute, then ramp up. */
    int32_t sw_out[450 * 4];
    int silent_frames = 0;
    for (int blk = 0; blk < 35; blk++) {
        sc_phono_process_interleaved(&st, in4, sw_out, 450u, 4u, SC_PHONO_FMT_S32_LE, 96000u, SC_PHONO_LINE, SC_PHONO_LINE, 0);
        for (int n = 0; n < 450; n++) {
            if (sw_out[n * 4 + 0] == 1) silent_frames++;
        }
    }
    assert(silent_frames >= 9500); /* 100 ms mute verified! */
    assert(st.layer[0].phase == SC_PHONO_ST_LINE);

    /* 4. NaN/Inf resilience on FLOAT_LE + crash/exit mute + unsupported format fail-safe mute. */
    float fnan[4 * 4] = {
        NAN,       INFINITY, 0.2f, -0.2f,
        -INFINITY, 0.25f,    0.1f, -0.1f
    };
    float fout[4 * 4];
    st.layer[0].phase = SC_PHONO_ST_PHONO;
    st.layer[0].cur_gain = sc_phono_mode_gain(SC_PHONO_5MV);
    assert(sc_phono_process_interleaved(&st, fnan, fout, 4u, 4u, SC_PHONO_FMT_FLOAT_LE, 96000u, SC_PHONO_5MV, SC_PHONO_LINE, 0) == 0);
    for (int i = 0; i < 16; i++) assert(isfinite(fout[i]));
    assert(fout[2] == fnan[2] && fout[3] == fnan[3]); /* Layer B LINE bit-exact passthrough */

    /* Exit mute silences PHONO Layer A even with hot input. */
    assert(sc_phono_process_interleaved(&st, in4, out4, 16u, 4u, SC_PHONO_FMT_S32_LE, 96000u, SC_PHONO_5MV, SC_PHONO_LINE, 1) == 0);
    for (int n = 0; n < 16; n++) assert(out4[n * 4 + 0] == 1 && out4[n * 4 + 1] == 1);

    /* Unsupported ALSA format (e.g. S24_3LE = 12) fail-safe mute via phono_writei_dispatch! */
    static int unsup_pcm;
    uint8_t unsup_buf[128 * 12];
    uint8_t unsup_sink[128 * 12];
    memset(unsup_buf, 0x5A, sizeof unsup_buf);
    memset(unsup_sink, 0xFF, sizeof unsup_sink);
    alsa_pcm_record(&unsup_pcm, 96000u, 4u, 12 /* unsupported */, 24u, 1);
    __atomic_store_n(&phono_is_player, 1, __ATOMIC_RELEASE);
    __atomic_store_n(&phono_exit_mute, 0, __ATOMIC_RELEASE);
    __atomic_store_n(&phono_mode[0], SC_PHONO_5MV, __ATOMIC_RELEASE);
    g_sink = (struct mock_alsa_sink){.dst = unsup_sink, .cap = sizeof unsup_sink, .frame_bytes = 12};
    assert(phono_writei_dispatch(&unsup_pcm, unsup_buf, 128u, mock_alsa_writei, NULL, NULL) == 128);
    for (size_t i = 0; i < sizeof unsup_sink; i++) assert(unsup_sink[i] == 0);

    unlink(cfg);
    unlink(brd);
    rmdir(dir);
    product_code_path = saved_board;
    four_deck_settings = saved_settings;
    dsp_originals[DSP_MASTER] = saved_orig;
    memset(&phono_state, 0, sizeof phono_state);
    memset(master_hifi, 0, sizeof master_hifi);
    printf("Isolation, single #172 Hermite, startup/exit/PHONO->LINE 100ms mute, fail-safe mute, console gate: PASS\n");
}

int main(void)
{
    assert(sc_phono_parse_mode("line") == SC_PHONO_LINE);
    assert(sc_phono_parse_mode("2mv\n") == SC_PHONO_2MV);
    assert(sc_phono_parse_mode("5mV") == SC_PHONO_5MV);
    assert(sc_phono_parse_mode("10MV") == SC_PHONO_10MV);
    assert(sc_phono_parse_mode("20mv") == SC_PHONO_20MV);
    assert(sc_phono_parse_mode("bogus") == SC_PHONO_LINE);

    test_poles_and_frequency_response();
    test_oxide_hifiberry_cascade_and_e2e_time();
    test_calibration_thdn_and_headroom();
    test_streaming_short_writes_and_retries();
    test_isolation_hermite_and_safety_guards();
    puts("test_phono_output ALL PASS");
    return 0;
}

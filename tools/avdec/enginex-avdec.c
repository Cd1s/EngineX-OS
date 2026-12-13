/*
 * enginex-avdec: lightweight streaming all-format audio decoder for EngineX OS.
 *
 * Dynamically loads the host's stock FFmpeg 4.4.3 shared libraries at runtime
 * (libavformat.so.58 / libavcodec.so.58 / libavutil.so.56 / libswresample.so.3,
 * shipped on Gen-1, Gen-2 armhf, and AZ04 arm64 Engine OS base images) and
 * streams mono float32 LE PCM to stdout in O(1) memory (< 4 MB RSS even on
 * multi-hour DJ sets). Carries no codec of its own and links only libc + libdl.
 *
 * Usage:
 *   enginex-avdec --check                        exit 0 if stock libav 58/56/3 loads, else 3
 *   enginex-avdec --probe <audio-path>           print key=value stream metadata to stdout
 *   enginex-avdec --framed <audio-path> [sr=0]   write 32-byte EXAD header then mono f32le PCM
 *   enginex-avdec <audio-path> [target-sr=22050] stream raw mono f32le PCM (sr=0 keeps native rate)
 */
#define _GNU_SOURCE
#include <dlfcn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <libavcodec/avcodec.h>
#include <libavformat/avformat.h>
#include <libavutil/avutil.h>
#include <libavutil/channel_layout.h>
#include <libavutil/opt.h>
#include <libswresample/swresample.h>

typedef struct {
    void *h_fmt;
    void *h_cod;
    void *h_utl;
    void *h_swr;

    unsigned (*avformat_version)(void);
    unsigned (*avcodec_version)(void);
    unsigned (*avutil_version)(void);
    unsigned (*swresample_version)(void);

    void (*av_log_set_level)(int);
    int (*avformat_open_input)(AVFormatContext **, const char *, AVInputFormat *, AVDictionary **);
    int (*avformat_find_stream_info)(AVFormatContext *, AVDictionary **);
    int (*av_find_best_stream)(AVFormatContext *, enum AVMediaType, int, int, AVCodec **, int);
    int (*av_read_frame)(AVFormatContext *, AVPacket *);
    void (*avformat_close_input)(AVFormatContext **);

    AVCodec *(*avcodec_find_decoder)(enum AVCodecID);
    const char *(*avcodec_get_name)(enum AVCodecID);
    AVCodecContext *(*avcodec_alloc_context3)(const AVCodec *);
    int (*avcodec_parameters_to_context)(AVCodecContext *, const AVCodecParameters *);
    int (*avcodec_open2)(AVCodecContext *, const AVCodec *, AVDictionary **);
    int (*avcodec_send_packet)(AVCodecContext *, const AVPacket *);
    int (*avcodec_receive_frame)(AVCodecContext *, AVFrame *);
    void (*avcodec_free_context)(AVCodecContext **);

    AVPacket *(*av_packet_alloc)(void);
    void (*av_packet_unref)(AVPacket *);
    void (*av_packet_free)(AVPacket **);
    AVFrame *(*av_frame_alloc)(void);
    void (*av_frame_unref)(AVFrame *);
    void (*av_frame_free)(AVFrame **);
    int64_t (*av_get_default_channel_layout)(int);
    int (*av_get_bytes_per_sample)(enum AVSampleFormat);

    struct SwrContext *(*swr_alloc_set_opts)(struct SwrContext *, int64_t, enum AVSampleFormat, int,
                                             int64_t, enum AVSampleFormat, int, int, void *);
    int (*swr_init)(struct SwrContext *);
    int (*swr_convert)(struct SwrContext *, uint8_t **, int, const uint8_t **, int);
    int (*swr_get_out_samples)(struct SwrContext *, int);
    void (*swr_free)(struct SwrContext **);
} av_api_t;

static void *dlopen_any(const char *const *names) {
    for (int i = 0; names[i] != NULL; i++) {
        void *h = dlopen(names[i], RTLD_NOW | RTLD_LOCAL);
        if (h) return h;
    }
    return NULL;
}

#define LOAD_SYM(handle, field) do { \
    *(void **)(&api->field) = dlsym((handle), #field); \
    if (!api->field) { \
        fprintf(stderr, "enginex-avdec: missing symbol %s\n", #field); \
        return -1; \
    } \
} while (0)

static int load_av_api(av_api_t *api) {
    memset(api, 0, sizeof(*api));
    static const char *const utl_names[] = {"libavutil.so.56", NULL};
    static const char *const swr_names[] = {"libswresample.so.3", NULL};
    static const char *const cod_names[] = {"libavcodec.so.58", NULL};
    static const char *const fmt_names[] = {"libavformat.so.58", NULL};

    api->h_utl = dlopen_any(utl_names);
    api->h_swr = dlopen_any(swr_names);
    api->h_cod = dlopen_any(cod_names);
    api->h_fmt = dlopen_any(fmt_names);
    if (!api->h_utl || !api->h_swr || !api->h_cod || !api->h_fmt) {
        fprintf(stderr, "enginex-avdec: failed to dlopen stock libav 58/56/3 (%s)\n", dlerror());
        return -1;
    }

    LOAD_SYM(api->h_fmt, avformat_version);
    LOAD_SYM(api->h_cod, avcodec_version);
    LOAD_SYM(api->h_utl, avutil_version);
    LOAD_SYM(api->h_swr, swresample_version);
    if ((api->avformat_version() >> 16) != LIBAVFORMAT_VERSION_MAJOR ||
        (api->avcodec_version() >> 16) != LIBAVCODEC_VERSION_MAJOR ||
        (api->avutil_version() >> 16) != LIBAVUTIL_VERSION_MAJOR ||
        (api->swresample_version() >> 16) != LIBSWRESAMPLE_VERSION_MAJOR) {
        fprintf(stderr, "enginex-avdec: ABI mismatch (got %u/%u/%u/%u, built for %d/%d/%d/%d)\n",
                api->avformat_version() >> 16, api->avcodec_version() >> 16,
                api->avutil_version() >> 16, api->swresample_version() >> 16,
                LIBAVFORMAT_VERSION_MAJOR, LIBAVCODEC_VERSION_MAJOR,
                LIBAVUTIL_VERSION_MAJOR, LIBSWRESAMPLE_VERSION_MAJOR);
        return -1;
    }

    LOAD_SYM(api->h_utl, av_log_set_level);
    LOAD_SYM(api->h_utl, av_frame_alloc);
    LOAD_SYM(api->h_utl, av_frame_unref);
    LOAD_SYM(api->h_utl, av_frame_free);
    LOAD_SYM(api->h_utl, av_get_default_channel_layout);
    LOAD_SYM(api->h_utl, av_get_bytes_per_sample);

    LOAD_SYM(api->h_swr, swr_alloc_set_opts);
    LOAD_SYM(api->h_swr, swr_init);
    LOAD_SYM(api->h_swr, swr_convert);
    LOAD_SYM(api->h_swr, swr_get_out_samples);
    LOAD_SYM(api->h_swr, swr_free);

    LOAD_SYM(api->h_cod, avcodec_find_decoder);
    LOAD_SYM(api->h_cod, avcodec_get_name);
    LOAD_SYM(api->h_cod, avcodec_alloc_context3);
    LOAD_SYM(api->h_cod, avcodec_parameters_to_context);
    LOAD_SYM(api->h_cod, avcodec_open2);
    LOAD_SYM(api->h_cod, avcodec_send_packet);
    LOAD_SYM(api->h_cod, avcodec_receive_frame);
    LOAD_SYM(api->h_cod, avcodec_free_context);
    LOAD_SYM(api->h_cod, av_packet_alloc);
    LOAD_SYM(api->h_cod, av_packet_unref);
    LOAD_SYM(api->h_cod, av_packet_free);

    LOAD_SYM(api->h_fmt, avformat_open_input);
    LOAD_SYM(api->h_fmt, avformat_find_stream_info);
    LOAD_SYM(api->h_fmt, av_find_best_stream);
    LOAD_SYM(api->h_fmt, av_read_frame);
    LOAD_SYM(api->h_fmt, avformat_close_input);
    return 0;
}

static void put_le32(uint8_t *dst, uint32_t v) {
    dst[0] = (uint8_t)(v & 0xffU);
    dst[1] = (uint8_t)((v >> 8) & 0xffU);
    dst[2] = (uint8_t)((v >> 16) & 0xffU);
    dst[3] = (uint8_t)((v >> 24) & 0xffU);
}

static int emit_converted(av_api_t *api, struct SwrContext *swr,
                          const uint8_t **in_data, int in_samples,
                          float **out_buf, int *out_cap) {
    int est = api->swr_get_out_samples(swr, in_samples);
    if (est < 0) return -1;
    int need = est + 256;
    if (need < 16384) need = 16384;
    if (need > *out_cap) {
        if (need > (16 << 20)) return -1;
        float *nb = (float *)realloc(*out_buf, (size_t)need * sizeof(float));
        if (!nb) return -1;
        *out_buf = nb;
        *out_cap = need;
    }
    uint8_t *dst[1] = {(uint8_t *)(*out_buf)};
    int got = api->swr_convert(swr, dst, *out_cap, in_data, in_samples);
    if (got < 0) return -1;
    if (got > 0) {
        if (fwrite(*out_buf, sizeof(float), (size_t)got, stdout) != (size_t)got) {
            return -1;
        }
    }
    return got;
}

/* Native-rate frames cannot produce more samples than the input frame plus the
 * resampler's small delay. Avoid a swr_get_out_samples query for every codec
 * frame while keeping the same swr_convert path and PCM values. */
static int emit_converted_native_rate(av_api_t *api, struct SwrContext *swr,
                                      const uint8_t **in_data, int in_samples,
                                      float **out_buf, int *out_cap) {
    int need = in_samples + 256;
    if (need < 16384) need = 16384;
    if (need > *out_cap) {
        if (need > (16 << 20)) return -1;
        float *nb = (float *)realloc(*out_buf, (size_t)need * sizeof(float));
        if (!nb) return -1;
        *out_buf = nb;
        *out_cap = need;
    }
    uint8_t *dst[1] = {(uint8_t *)(*out_buf)};
    int got = api->swr_convert(swr, dst, *out_cap, in_data, in_samples);
    if (got < 0) return -1;
    if (got > 0 && fwrite(*out_buf, sizeof(float), (size_t)got, stdout) != (size_t)got) {
        return -1;
    }
    return got;
}

static int parse_target_sr(const char *s, int *out_sr) {
    char *end = NULL;
    long v = strtol(s, &end, 10);
    if (!s[0] || !end || *end != '\0' || v < 0 || v > 384000) return -1;
    if (v != 0 && v < 8000) return -1;
    *out_sr = (int)v;
    return 0;
}

int main(int argc, char **argv) {
    if (argc < 2) {
        fprintf(stderr, "Usage: enginex-avdec --check | --probe <path> | --framed <path> [sr=0] | <path> [sr=22050]\n");
        return 2;
    }
    av_api_t api;
    if (strcmp(argv[1], "--check") == 0) {
        if (load_av_api(&api) != 0) return 3;
        return 0;
    }

    int probe_only = 0;
    int framed_mode = 0;
    const char *path = NULL;
    int target_sr = 22050;
    if (strcmp(argv[1], "--probe") == 0) {
        if (argc < 3) {
            fprintf(stderr, "Usage: enginex-avdec --probe <audio-path>\n");
            return 2;
        }
        probe_only = 1;
        path = argv[2];
    } else if (strcmp(argv[1], "--framed") == 0) {
        if (argc < 3) {
            fprintf(stderr, "Usage: enginex-avdec --framed <audio-path> [target-sr=0]\n");
            return 2;
        }
        framed_mode = 1;
        path = argv[2];
        target_sr = 0;
        if (argc >= 4 && parse_target_sr(argv[3], &target_sr) != 0) {
            fprintf(stderr, "enginex-avdec: invalid target_sr %s\n", argv[3]);
            return 2;
        }
    } else {
        path = argv[1];
        if (argc >= 3 && parse_target_sr(argv[2], &target_sr) != 0) {
            fprintf(stderr, "enginex-avdec: invalid target_sr %s\n", argv[2]);
            return 2;
        }
    }

    if (load_av_api(&api) != 0) return 3;
    api.av_log_set_level(AV_LOG_QUIET);

    AVFormatContext *fmt = NULL;
    if (api.avformat_open_input(&fmt, path, NULL, NULL) < 0) {
        fprintf(stderr, "enginex-avdec: open failed: %s\n", path);
        return 1;
    }
    if (api.avformat_find_stream_info(fmt, NULL) < 0) {
        fprintf(stderr, "enginex-avdec: find_stream_info failed\n");
        api.avformat_close_input(&fmt);
        return 1;
    }
    AVCodec *dec = NULL;
    int stream_idx = api.av_find_best_stream(fmt, AVMEDIA_TYPE_AUDIO, -1, -1, &dec, 0);
    if (stream_idx < 0) {
        fprintf(stderr, "enginex-avdec: no audio stream found\n");
        api.avformat_close_input(&fmt);
        return 1;
    }
    AVCodecParameters *par = fmt->streams[stream_idx]->codecpar;
    if (!dec) dec = api.avcodec_find_decoder(par->codec_id);
    if (!dec) {
        fprintf(stderr, "enginex-avdec: decoder not found\n");
        api.avformat_close_input(&fmt);
        return 1;
    }
    AVCodecContext *ctx = api.avcodec_alloc_context3(dec);
    if (!ctx || api.avcodec_parameters_to_context(ctx, par) < 0 || api.avcodec_open2(ctx, dec, NULL) < 0) {
        fprintf(stderr, "enginex-avdec: codec open failed\n");
        if (ctx) api.avcodec_free_context(&ctx);
        api.avformat_close_input(&fmt);
        return 1;
    }
    if (ctx->sample_rate < 8000 || ctx->sample_rate > 384000 || ctx->channels < 1 || ctx->channels > 32) {
        fprintf(stderr, "enginex-avdec: invalid stream params sr=%d ch=%d\n", ctx->sample_rate, ctx->channels);
        api.avcodec_free_context(&ctx);
        api.avformat_close_input(&fmt);
        return 1;
    }

    int bits = par->bits_per_raw_sample;
    if (bits <= 0) bits = par->bits_per_coded_sample;
    if (bits <= 0) bits = api.av_get_bytes_per_sample(ctx->sample_fmt) * 8;
    if (bits <= 0) bits = 16;
    const char *codec_name = api.avcodec_get_name(par->codec_id);
    if (!codec_name) codec_name = "unknown";

    if (probe_only) {
        double dur_s = 0.0;
        if (fmt->duration != AV_NOPTS_VALUE && fmt->duration > 0) {
            dur_s = (double)fmt->duration / (double)AV_TIME_BASE;
        }
        const char *fmt_name = (fmt->iformat && fmt->iformat->name) ? fmt->iformat->name : "unknown";
        printf("sample_rate=%d\nchannels=%d\nbits=%d\ncodec=%s\nformat=%s\nduration_s=%.6f\n",
               ctx->sample_rate, ctx->channels, bits, codec_name, fmt_name, dur_s);
        fflush(stdout);
        api.avcodec_free_context(&ctx);
        api.avformat_close_input(&fmt);
        return 0;
    }

    if (target_sr == 0) {
        target_sr = ctx->sample_rate;
    }

    int64_t in_layout = ctx->channel_layout ? (int64_t)ctx->channel_layout : api.av_get_default_channel_layout(ctx->channels);
    if (in_layout == 0) {
        fprintf(stderr, "enginex-avdec: unsupported channel layout for %d channels\n", ctx->channels);
        api.avcodec_free_context(&ctx);
        api.avformat_close_input(&fmt);
        return 1;
    }
    struct SwrContext *swr = api.swr_alloc_set_opts(
        NULL,
        AV_CH_LAYOUT_MONO, AV_SAMPLE_FMT_FLT, target_sr,
        in_layout, ctx->sample_fmt, ctx->sample_rate,
        0, NULL
    );
    if (!swr || api.swr_init(swr) < 0) {
        fprintf(stderr, "enginex-avdec: swr_init failed\n");
        if (swr) api.swr_free(&swr);
        api.avcodec_free_context(&ctx);
        api.avformat_close_input(&fmt);
        return 1;
    }

    static char stdout_buf[65536];
    setvbuf(stdout, stdout_buf, _IOFBF, sizeof(stdout_buf));

    if (framed_mode) {
        uint8_t hdr[32];
        memset(hdr, 0, sizeof(hdr));
        memcpy(hdr, "EXAD", 4);
        put_le32(hdr + 4, (uint32_t)target_sr);
        put_le32(hdr + 8, (uint32_t)ctx->channels);
        put_le32(hdr + 12, (uint32_t)bits);
        size_t clen = strlen(codec_name);
        if (clen > 15) clen = 15;
        memcpy(hdr + 16, codec_name, clen);
        if (fwrite(hdr, 1, sizeof(hdr), stdout) != sizeof(hdr)) {
            api.swr_free(&swr);
            api.avcodec_free_context(&ctx);
            api.avformat_close_input(&fmt);
            return 1;
        }
    }

    AVPacket *pkt = api.av_packet_alloc();
    AVFrame *frame = api.av_frame_alloc();
    if (!pkt || !frame) {
        if (frame) api.av_frame_free(&frame);
        if (pkt) api.av_packet_free(&pkt);
        api.swr_free(&swr);
        api.avcodec_free_context(&ctx);
        api.avformat_close_input(&fmt);
        return 1;
    }
    float *out_buf = NULL;
    int out_cap = 0;
    int rc = 0;

    int read_ret;
    while ((read_ret = api.av_read_frame(fmt, pkt)) >= 0) {
        if (pkt->stream_index == stream_idx) {
            for (;;) {
                int sret = api.avcodec_send_packet(ctx, pkt);
                int drained = 0;
                if (sret >= 0 || sret == AVERROR(EAGAIN)) {
                    while (api.avcodec_receive_frame(ctx, frame) >= 0) {
                        drained = 1;
                        int emitted = target_sr == ctx->sample_rate
                            ? emit_converted_native_rate(&api, swr, (const uint8_t **)frame->extended_data, frame->nb_samples, &out_buf, &out_cap)
                            : emit_converted(&api, swr, (const uint8_t **)frame->extended_data, frame->nb_samples, &out_buf, &out_cap);
                        if (emitted < 0) {
                            rc = 1;
                            api.av_frame_unref(frame);
                            break;
                        }
                        api.av_frame_unref(frame);
                    }
                }
                if (rc != 0) break;
                if (sret == AVERROR(EAGAIN)) {
                    if (!drained) {
                        fprintf(stderr, "enginex-avdec: decoder stalled on EAGAIN\n");
                        rc = 1;
                        break;
                    }
                    continue;
                }
                break;
            }
        }
        api.av_packet_unref(pkt);
        if (rc != 0) break;
    }
    if (rc == 0 && read_ret != AVERROR_EOF) {
        fprintf(stderr, "enginex-avdec: read failed (%d)\n", read_ret);
        rc = 1;
    }

    if (rc == 0) {
        api.avcodec_send_packet(ctx, NULL);
        while (api.avcodec_receive_frame(ctx, frame) >= 0) {
            int emitted = target_sr == ctx->sample_rate
                ? emit_converted_native_rate(&api, swr, (const uint8_t **)frame->extended_data, frame->nb_samples, &out_buf, &out_cap)
                : emit_converted(&api, swr, (const uint8_t **)frame->extended_data, frame->nb_samples, &out_buf, &out_cap);
            if (emitted < 0) {
                rc = 1;
                api.av_frame_unref(frame);
                break;
            }
            api.av_frame_unref(frame);
        }
    }
    if (rc == 0) {
        for (;;) {
            int got = emit_converted(&api, swr, NULL, 0, &out_buf, &out_cap);
            if (got < 0) { rc = 1; break; }
            if (got == 0) break;
        }
    }

    if (fflush(stdout) != 0) rc = 1;
    free(out_buf);
    api.av_frame_free(&frame);
    api.av_packet_free(&pkt);
    api.swr_free(&swr);
    api.avcodec_free_context(&ctx);
    api.avformat_close_input(&fmt);
    return rc;
}

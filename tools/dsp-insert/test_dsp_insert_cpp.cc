#include "dsp_insert.h"
#include <type_traits>
static_assert(std::is_standard_layout<ex_dsp_capability>::value, "C capability layout");
static_assert(std::is_standard_layout<ex_dsp_command>::value, "C command layout");
int main()
{
    ex_dsp_capability cap{};
    return ex_dsp_describe(nullptr, &cap) == EX_DSP_UNSUPPORTED ? 0 : 1;
}

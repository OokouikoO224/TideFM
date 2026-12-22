#include <algorithm>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>
#include "tags.hpp"
#include "dr_mp3.h"
#include "dr_wav.h"
#include "dr_flac.h"
#define STB_VORBIS_HEADER_ONLY
#include "stb_vorbis.c"

using namespace fm;
// The bundled dr_libs' Linux _w helpers require custom allocators for conversion.
// ASCII fixture paths let us call the equivalent narrow-path entry points instead.
static std::string narrow(const wchar_t* path) {
    const std::wstring w(path);
    return std::string(w.begin(), w.end());
}
static FILE* fm_wfopen_shared(const wchar_t* path) {
    return std::fopen(narrow(path).c_str(), "rb");
}
#define drwav_init_file_w(w,p,a) drwav_init_file(w, narrow(p).c_str(), a)
#define drflac_open_file_w(p,a) drflac_open_file(narrow(p).c_str(), a)
#define drmp3_init_file_w(m,p,a) drmp3_init_file(m, narrow(p).c_str(), a)
#include "decoder.inc"
#undef drwav_init_file_w
#undef drflac_open_file_w
#undef drmp3_init_file_w
static void check(bool condition, const std::string& message) {
    if (!condition) throw std::runtime_error(message);
}

template<typename T>
static std::vector<int16_t> test(const std::string& name, bool tagged) {
    const std::string path = "fixtures/" + name;
    T src(std::wstring(path.begin(), path.end()));
    check(src.rate == 48000 && src.channels == 2, name + " format");
    const auto length = src.length();
    std::vector<int16_t> pcm;
    int16_t block[4096 * 2];
    while (auto n = src.read(block, 4096)) {
        check(n <= 4096 && pcm.size() < 620000, name + " invalid frame count");
        pcm.insert(pcm.end(), block, block + n * 2);
    }
    const auto frames = pcm.size() / 2;
    check(std::abs(double(length)-288000) <= 2304 && std::abs(double(frames)-288000) <= 2304,
          name + " wrong duration");
    double power = 0;
    int peak = 0;
    for (int x : pcm) {
        power += x*x;
        peak = std::max(peak, std::abs(x));
    }
    const double rms = std::sqrt(power / pcm.size()) / 32768;
    check(rms > 0.01 && rms < 0.5 && peak < 32767, name + " silent or clipped");
    check(src.seek(96000) && src.read(block, 1024) == 1024, name + " seek/read failed");
    TrackTags tags;
    FILE* file = std::fopen(path.c_str(), "rb");
    check(file != nullptr, name + " open for metadata");
    read_tags(file, tags);
    std::fclose(file);
    const auto label = format_track(tags, "Drive");
    check(label == (tagged ? "Radio Demo - 海岸试音" : "Drive"), name + " metadata: " + label);
    std::cout << "PASS " << name << " | 48 kHz stereo | " << frames << " frames"
              << " | RMS " << rms << " | seek 2s OK | " << label << '\n';
    return pcm;
}

int main() try {
    const auto wav = test<WavFile>("Drive.wav", false);
    const auto flac = test<FlacFile>("Drive.flac", true);
    check(wav == flac, "Lossless samples differ");
    std::cout << "PASS WAV = FLAC (PCM sample-by-sample)\n";
    test<Mp3File>("Drive.mp3", true);
    test<OggFile>("Drive.ogg", true);
    Mp3File bad(L"fixtures/broken.mp3");
    check(!bad.channels || bad.channels > 2 || !bad.rate, "Damaged MP3 unexpectedly accepted");
    std::cout << "PASS broken.mp3 rejected\n";
    return 0;
} catch (const std::exception& e) {
    std::cerr << "FAIL " << e.what() << '\n';
    return 1;
}

#pragma once

#include <cstring>

namespace lighting {

inline bool validCode(const char *code) {
    if (std::strlen(code) != 8 || !std::strcmp(code, "12345678") ||
        !std::strcmp(code, "87654321")) return false;
    bool varied = false;
    for (int i = 0; i < 8; ++i) {
        if (code[i] < '0' || code[i] > '9') return false;
        varied |= code[i] != code[0];
    }
    return varied;
}

// Reject the entire line on overflow or embedded control characters, so a
// truncated credential or a suffix of a discarded line cannot become a command.
class SerialInput {
public:
    void push(char c, void (*receive)(char *)) {
        if (c == '\n') {
            receive(bad_ ? nullptr : data_);
            volatile char *p = data_;
            for (size_t i = 0; i < sizeof(data_); ++i) p[i] = 0;
            used_ = 0;
            bad_ = cr_ = false;
        } else if (cr_) {
            bad_ = true;
        } else if (c == '\r') {
            cr_ = true;
        } else if (used_ == sizeof(data_) - 1 || (c != '\t' && (unsigned char)c < 32)) {
            bad_ = true;
        } else {
            data_[used_++] = c;
        }
    }

private:
    char data_[128]{};
    size_t used_ = 0;
    bool cr_ = false;
    bool bad_ = false;
};
}  // namespace lighting

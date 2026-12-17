# What CPython's errors="replace" does with byte sequences, on the application's interpreter.
# Every case is printed as  INPUT_HEX|OUTPUT_HEX so neither ssh nor PowerShell can reshape it.
import itertools
import sys
import unicodedata


def emit(raw):
    print("%s|%s" % (raw.hex(), raw.decode("utf-8", "replace").encode("utf-8", "backslashreplace").hex()))


print("# interpreter %s ucd %s" % (sys.version.split()[0], unicodedata.unidata_version))

# 1. Every single byte on its own, and after a valid character.
for value in range(0x100):
    emit(bytes([value]))
for value in range(0x100):
    emit(b"a" + bytes([value]) + b"b")

# 2. Every lead against the continuations that decide whether the sequence is valid.
CONTINUATIONS = [0x00, 0x41, 0x7F, 0x80, 0x9F, 0xA0, 0xBF]
for lead in range(0xC0, 0x100):
    for second in CONTINUATIONS:
        emit(bytes([lead, second]))
        emit(b"a" + bytes([lead, second]) + b"b")
        emit(bytes([lead, second, 0x41]))

# 3. The three- and four-octet forms whose second byte carries the constraint, with the third and
# fourth byte present, absent, and followed by text.
for lead, seconds in (
    (0xE0, (0x9F, 0xA0, 0xBF)),
    (0xED, (0x80, 0x9F, 0xA0, 0xBF)),
    (0xEE, (0x80, 0xBF)),
    (0xEF, (0x80, 0xBF)),
    (0xF0, (0x8F, 0x90, 0xBF)),
    (0xF4, (0x80, 0x8F, 0x90, 0xBF)),
):
    for second in seconds:
        for third in (0x00, 0x41, 0x80, 0xBF):
            emit(bytes([lead, second, third]))
            emit(bytes([lead, second]))
            emit(bytes([lead, second]) + b"x")
            emit(bytes([lead, second, third]) + b"x")
            emit(b"x" + bytes([lead, second, third]))

# 4. Two broken sequences side by side, and a valid one between them.
PAIRS = [
    (b"\xc0\x80", b"\xe0\x80\x80"),
    (b"\xed\xa0\x80", b"\xed\xbf\xbf"),
    (b"\xf0\x80\x80\x80", b"\xf4\x90\x80\x80"),
    (b"\xe3\x81", b"\xe3\x81\x82"),
    (b"\xff", b"\xfe"),
    (b"\xc2", b"\xc2\xa7"),
]
for first, second in PAIRS:
    emit(first + second)
    emit(first + b"ok" + second)

# 5. Long runs of nothing but continuation bytes, and of truncated leads.
emit(b"\x80" * 8)
emit(b"\xe3" + b"\x81" * 8)
emit(b"".join([b"\xc2"] * 8))

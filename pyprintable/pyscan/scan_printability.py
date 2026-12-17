# What this asks: which code points does an interpreter call printable, over all of U+0000..U+10FFFF.
#
# It prints a hex bitmap - one bit per code point, LSB first within each byte, wrapped at 200 characters
# per line - and says on stderr what it measured:
#
#   VERSION <unicodedata.unidata_version> <sys.version>
#   TRUE <number of set bits> BYTES <length>
#
# Run it on the interpreter whose spelling the port has to match, not on whatever python is on PATH. The
# application runs on the virtualenv interpreter of D:/code/github_backup, whose unicodedata version is
# pinned with it; on the same WSL host /usr/bin/python3 is a newer CPython with a newer Unicode, and a
# comparison against that answers a different question (see ../README.md for both counts).
#
#   Get-Content -Raw tools\pyprintable\pyscan\scan_printability.py | ssh javrename `
#     "wsl -e /mnt/d/code/github_backup/.venv/Scripts/python.exe -u -" > gb-py311-printable.hex.txt
#
# The predicate is CPython's own str.isprintable(), called on each character rather than restated from
# unicodedata categories: the point of the measurement is what this build answers, and restating the rule
# would measure my reading of it instead. The surrogates are asked too - Python holds them as characters
# and answers False, which is the answer Go's unicode.IsPrint gives for the same code points, so that
# block produces no difference in either direction.
import sys
import unicodedata

MAX = 0x110000

bits = bytearray(MAX // 8)
set_bits = 0

for code in range(MAX):
    try:
        printable = chr(code).isprintable()
    except Exception:
        printable = False

    if printable:
        bits[code >> 3] |= 1 << (code & 7)
        set_bits += 1

text = bits.hex()

for index in range(0, len(text), 200):
    sys.stdout.write(text[index:index + 200])
    sys.stdout.write("\n")

sys.stderr.write("VERSION %s %s\n" % (unicodedata.unidata_version,
                                      " ".join(sys.version.split())))
sys.stderr.write("TRUE %d BYTES %d\n" % (set_bits, len(bits)))

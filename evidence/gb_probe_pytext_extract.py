# Vectors for the extracted pytext package, measured on the application's own interpreter.
# Prints one line per case as: NAME|INPUT_ESCAPED|RESULT_OR_ERROR_TYPE|RESULT_VALUE
import base64
import binascii
import sys
import unicodedata


def esc(text):
    return "".join(
        ch if 0x20 <= ord(ch) < 0x7F else ("\\U%08x" % ord(ch) if ord(ch) > 0xFFFF else "\\u%04x" % ord(ch))
        for ch in text
    )


def printable(value):
    # Every answer is printed as pure ASCII so the record survives ssh and PowerShell unchanged.
    return repr(value).encode("ascii", "backslashreplace").decode("ascii")


def ask(name, value, call):
    try:
        result = call()
    except Exception as error:  # noqa: BLE001 - the type is part of the contract
        print("%s|%s|%s|%s" % (name, esc(value), type(error).__name__, printable(error)))
        return
    print("%s|%s|ok|%s" % (name, esc(value), printable(result)))


print("interpreter|%s|%s|" % (sys.version.split()[0], unicodedata.unidata_version))

# int() read text after stripping exactly the blanks Python skips. The port's ParseUint asks the same
# question and then hands the digits to Go's unsigned parser, so only this side is measured here.
for text in (
    "12",
    "  12\t\n",
    "+5",
    "-0",
    "\u00a01",          # NBSP, Zs: int() accepts
    "\u00851",          # NEL: int() accepts
    "\u200b1",          # zero width space: not stripped by int()
    "\ufeff1",          # BOM
    "\x1c1",            # information separator, Cc
    "1_0",
    "_1",
    "1_",
    "0000012",
    "١٢",               # Arabic-Indic digits, Nd
    "１２",             # fullwidth digits, Nd
    "\u0967\u0968",     # Devanagari digits, Nd
    "2\u00b2",          # superscript two, No: not a decimal digit
    "\U0001d7ce1",      # MATHEMATICAL BOLD DIGIT ZERO, Nd
    "",
    " ",
    "1.0",
    "0x10",
    "١१",
):
    ask("int", text, lambda text=text: int(text))

# str.isdigit and str.strip over the same set, for comparison.
for text in ("\u00a01", "\x1c1", "\u00b2", "١१", "1_0"):
    ask("isdigit", text, lambda text=text: text.isdigit())
    ask("strip", text, lambda text=text: text.strip())

# base64.b64decode(str, validate=False)
for text in (
    "aGVsbG8=",
    "aGVsbG8",
    "a",
    "=",
    "a=",
    "ab=",
    "abc=",
    "abcd=e",
    "a b c d=",
    "////",
    "\u00e9",
    "a\u00e9",
):
    ask("b64decode", text, lambda text=text: base64.b64decode(text))

# bytes decoded with errors="replace", which is what a percent decoder does. These rows carry the
# input as HEX (its own octets, not a text), so nothing about them depends on an encoding guess.
for raw in (
    b"\xff",
    b"\xe3\x81",
    b"a\xffb",
    b"\xed\xa0\x80",
    b"\xc0\x80",
    b"\xe0\x80\x80",
    b"\xf0\x80\x80\x80",
    b"\xf4\x90\x80\x80",
):
    ask("utf8replace_bytes", raw.hex(), lambda raw=raw: raw.decode("utf-8", "replace").encode("utf-8").hex())

# The table the port keeps, for the record: the count and digest this package pins.
import hashlib

bits = bytes(1 if chr(code).isprintable() else 0 for code in range(0x110000))
print("printable_digest|%d||%s" % (sum(bits), hashlib.sha256(bits).hexdigest()))

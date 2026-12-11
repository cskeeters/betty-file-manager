# Shared clipboard helpers for bfm plugins.
#
# Supports macOS and BSD (pbcopy/pbpaste), Wayland (wl-clip-paste tools),
# and X11 (xclip / xsel). Source this file, then use:
#
#   some text | clipboard_copy     # copy stdin to clipboard
#   clipboard_paste                # print clipboard contents to stdout

clipboard_copy() {
    if command -v pbcopy >/dev/null 2>&1; then
        pbcopy                       # macOS and *BSD
    elif command -v wl-copy >/dev/null 2>&1; then
        wl-copy                      # Wayland
    elif command -v xclip >/dev/null 2>&1; then
        xclip -selection clipboard   # X11
    elif command -v xsel >/dev/null 2>&1; then
        xsel --clipboard --input     # X11
    else
        echo "copy_path: no clipboard tool found (need pbcopy, wl-copy, xclip, or xsel)" >&2
        return 1
    fi
}

clipboard_paste() {
    if command -v pbpaste >/dev/null 2>&1; then
        pbpaste                      # macOS and *BSD
    elif command -v wl-paste >/dev/null 2>&1; then
        wl-paste                     # Wayland
    elif command -v xclip >/dev/null 2>&1; then
        xclip -selection clipboard -o  # X11
    elif command -v xsel >/dev/null 2>&1; then
        xsel --clipboard --output    # X11
    else
        return 1
    fi
}
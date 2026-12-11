#!/usr/bin/env bash

# Provides styleln(), style(), gray(), rgb() and several strings $RESET, $RED, $BOLD, etc.
#
# style "<STYLE>" "<CONTENT>"
# styleln "<STYLE>" "<CONTENT>"
# gray <0-255>
# rgb <0-255> <0-255> <0-255>
#
# Usage:
#   styleln "$RED$BOLD" "Error: couldn't open file"
#
#   IF=$(style "$BOLD" "if")
#   styleln "$GREEN" "$IF you want to go"
#
#   DIM=$(gray 80)
#   styleln "$DIM" "---"

# Test functions by running directly
# ./termstyle.sh

readonly     RESET=$'\x1b[0m'
readonly      BOLD=$'\x1b[1m'
readonly       DIM=$'\x1b[2m'
readonly        LI=$'\x1b[2m' # Same as DIM
readonly UNDERLINE=$'\x1b[4m'
readonly   INVERSE=$'\x1b[7m'
readonly    HIDDEN=$'\x1b[8m' # for passwords

readonly  BLACK=$'\x1b[30m'
readonly    RED=$'\x1b[31m'
readonly  GREEN=$'\x1b[32m'
readonly YELLOW=$'\x1b[33m'
readonly   BLUE=$'\x1b[34m'
readonly PURPLE=$'\x1b[35m'
readonly   CYAN=$'\x1b[36m'
readonly  WHITE=$'\x1b[37m'

readonly  BG_BLACK=$'\x1b[40m'
readonly    BG_RED=$'\x1b[41m'
readonly  BG_GREEN=$'\x1b[42m'
readonly BG_YELLOW=$'\x1b[43m'
readonly   BG_BLUE=$'\x1b[44m'
readonly BG_PURPLE=$'\x1b[45m'
readonly   BG_CYAN=$'\x1b[46m'
readonly  BG_WHITE=$'\x1b[47m'

# Outputs VT100 code for forground gray according to integer
# 0 (black) to 255 (white)
gray() {
    local val="$1"

    # Clamp input between 0 and 255
    (( val < 0 )) && val=0
    (( val > 255 )) && val=255

    # Check if TrueColor is supported via COLORTERM
    if [[ "${COLORTERM:-}" =~ (truecolor|24bit) ]]; then
        # Linearly interpolate 0-100 across 0-255 RGB channels
        printf '\e[38;2;%d;%d;%dm' "$val" "$val" "$val"
    else
        # Fallback to 256-color palette approach
        if (( val == 0 )); then
            printf '\e[38;5;16m' # Pure black
        elif (( val == 255 )); then
            printf '\e[38;5;255m' # Pure white
        else
            local index=$(( (val - 1) * 24 / 254 ))
            local color_code=$(( 232 + index ))
            printf '\e[38;5;%dm' "$color_code"
        fi
    fi
}

grey() {
    gray $@
}

rgb() {
    printf '\e[38;2;%d;%d;%dm' "$1" "$2" "$3"
}


# Usage: style "STYLE_CODE" "Content with optional nested style calls"
style() {
    local STYLE="$1"
    local CONTENT="$2"

    # Hierarchical composition fix:
    # If CONTENT contains a reset sequence, re-apply the current outer style right after it.
    local FIXED_CONTENT="${CONTENT//${RESET}/${RESET}${STYLE}}"

    printf '%s%s%s%s' "$STYLE" "$FIXED_CONTENT" "$RESET"
}

# For outputing content directly
styleln() {
    printf '%s\n' "$(style "$@")"
}

test_gray() {
    for i in $(seq 0 255); do
        gray $i
        echo "Color $i"
    done
}

test_rgb() {
    styleln "$(rgb 255   0   0)" "Red"
    styleln "$(rgb   0 255   0)" "Green"
    styleln "$(rgb   0   0 255)" "Blue"
}

if [[ "$0" =~ .*termstyle.sh ]]; then
    # test_gray
    # test_rgb

    G=$(style "$(gray 70)" "+")
    style "$BOLD$RED" "Nested ($G) red"
fi

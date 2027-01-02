import "unicode"

func secondHighest(s string) int {
    largest := -1
    second := -1

    for i := range s {
        if unicode.IsDigit(rune(s[i])) && int(s[i] - '0') > largest {
            second = largest
            largest = int(s[i] - '0')
        } else if unicode.IsDigit(rune(s[i])) && int(s[i] - '0') > second && int(s[i] - '0') < largest {
            second = int(s[i] - '0')
        }
    }

    return second
}

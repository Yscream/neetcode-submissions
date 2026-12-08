func isPalindrome(s string) bool {
	flatString := ""
	revFlatString := ""
	b := byte(0)

	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			b = s[i]
			if isASCIISpecialSymbol(b) {
				continue
			}

			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}

			if (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') {
				flatString = flatString + string(b)
				revFlatString = string(b) + revFlatString
			}
		}
	}

	if flatString == revFlatString {
		return true
	}

	return false
}

func isASCIISpecialSymbol(b byte) bool {
	return (b >= 33 && b <= 47) ||
		(b >= 58 && b <= 64) ||
		(b >= 91 && b <= 96) ||
		(b >= 123 && b <= 126)
}

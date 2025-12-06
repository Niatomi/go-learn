package split

func Split(s string, sep rune) []string {
	var res []string
	var wordBuf []rune

	for _, c := range s {
		if c == sep {
			res = append(res, string(wordBuf))
			wordBuf = make([]rune, 0)
			continue
		}
		wordBuf = append(wordBuf, c)
	}
	if len(wordBuf) != 0 {
		res = append(res, string(wordBuf))
	}
	return res
}

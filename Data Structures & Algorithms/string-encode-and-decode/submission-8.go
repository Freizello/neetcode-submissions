type Solution struct{}

var delimiter string = "#"
var lenDelimiter string = ">"

// <len> + > + <firstString_char_count> + # + <first_string><secondString_char_count>#<second_string>

func (s *Solution) Encode(strs []string) string {
	var encodedStr string
	lenPref := len(strs)
	encodedStr = strconv.Itoa(lenPref)+lenDelimiter
	
	for i := 0; i < lenPref; i++ {
		lenStr :=  len(strs[i])
		encodedStr += fmt.Sprintf("%d%s%s", lenStr, delimiter, strs[i])
	}
	return encodedStr
}

func (s *Solution) Decode(encoded string) []string {
	// var lenPref int
	// enc := encoded	
	// lenIdx := strings.Index(enc, lenDelimiter)
	// lenPref, _ = strconv.Atoi(enc[:lenIdx])
	lenIdx := strings.Index(encoded, lenDelimiter)
	lenPref, _ := strconv.Atoi(encoded[:lenIdx])
	enc := encoded[lenIdx+1:]
	// enc = enc[lenIdx+1:] // <len>#<payload>

	var out []string = make([]string, lenPref)
	for lenIter := 0; lenIter < lenPref; lenIter++ {
		delIdx := strings.Index(enc, delimiter)
		
		startWord := delIdx+1
		lenWord, _ := strconv.Atoi(enc[:delIdx])
		
		out[lenIter] = enc[startWord : startWord+lenWord]
		
		enc = enc[delIdx+lenWord+1:]
	}

	return out
	
}

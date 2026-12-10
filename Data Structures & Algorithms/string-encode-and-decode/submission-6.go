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
	var lenPref int
	// // decodedStr := make([]string, lenPref)
	// // if err != nil {
	// // 	return decodedStr
	// // }
	enc := encoded	
	lenIdx := strings.Index(enc, lenDelimiter)
	lenPref, _ = strconv.Atoi(enc[:lenIdx])
	enc = enc[lenIdx+1:] // <len>#<payload>

	var out []string = make([]string, lenPref)
	for lenIter := 0; lenIter < lenPref; lenIter++ {
		delIdx := strings.Index(enc, delimiter)
		
		startWord := delIdx+1
		lenWord, _ := strconv.Atoi(enc[:delIdx])
		
		out[lenIter] = string(enc[startWord:startWord+lenWord])
		
		enc = enc[delIdx+lenWord+1:]
	}

	return out
	
}

	
		
	// var str string = ""
	// i := 0
	// enc := encoded
	// for _, char := range enc {
	// 	if string(char) == lenDelimiter {
	// 		lenPref = strconv.Atoi(str)
	// 		str = ""
	// 		continue
	// 	}

	// 	if string(char) == delimiter {
	// 		if i < lenPref {
	// 			decodedStr[i] = str
	// 			i++
	// 		} else {
	// 			return decodedStr
	// 		}
	// 		str = ""
	// 		continue
	// 	}
	// 	if char == 0 {
	// 		str+="0"
	// 	} else {
	// 		str+=string(char)
	// 	}
	// }
	// return decodedStr
// }

package utils

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

func ExchangeBase16ToBinary(str interface{}) []byte {
	return Base16ToBinary(str)
}

func Base16ToBinary(str interface{}) []byte {
	hexStr := str.(string)
	bytes, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil
	}
	return bytes
}

func convertHexStringToByteArray(hexString string) ([]byte, error) {
	if len(hexString)%2 != 0 {
		return nil, fmt.Errorf("the hex string must have an even number of characters")
	}

	bytes := make([]byte, len(hexString)/2)
	for i := 0; i < len(hexString); i += 2 {
		hexSubstring := hexString[i : i+2]
		byteValue, err := hex.DecodeString(hexSubstring)
		if err != nil {
			return nil, err
		}
		bytes[i/2] = byteValue[0]
	}

	return bytes, nil
}

func Remove0xPrefix(str interface{}) string {
	s := str.(string)
	if strings.HasPrefix(s, "0x") {
		return s[2:]
	}
	return s
}

func StringToBase64(pt interface{}) string {
	plainText := pt.(string)
	return base64.StdEncoding.EncodeToString([]byte(plainText))
}

func Base64ToBinary(pt interface{}) []byte {
	plainText := pt.(string)
	bytes, err := base64.StdEncoding.DecodeString(plainText)
	if err != nil {
		return nil
	}
	return bytes
}

// You'll need a base58 library to implement this part
func Base58ToBinary(pt interface{}) []byte {
	// return Base58.Decode(pt.(string))
	return nil
}

// func (e *Exchange) BinaryConcat(a, b interface{}) []byte {
// 	var first, second []byte
// 	if s, ok := a.(string); ok {
// 		first = []byte(s)
// 	} else {
// 		first = a.([]byte)
// 	}
// 	if s, ok := b.(string); ok {
// 		second = []byte(s)
// 	} else {
// 		second = b.([]byte)
// 	}
// 	return append(first, second...)
// }

func BinaryConcat(parts ...interface{}) []byte {
	var result []byte
	for _, part := range parts {
		switch v := part.(type) {
		case string:
			result = append(result, []byte(v)...)
		case []byte:
			result = append(result, v...)
		default:
			panic("BinaryConcat: unsupported type, only string and []byte are allowed")
		}
	}
	return result
}

func BinaryConcatArray(a interface{}) string {
	// return a.(string) // stub
	return ""
}

func NumberToBE(n, padding interface{}) string {
	// return n.(string) // stub
	return ""
}

func BinaryToHex(buff []byte) string {
	return strings.ToLower(hex.EncodeToString(buff))
}

func BinaryToBase16(buff2 interface{}) string {
	buff := buff2.([]byte)
	return BinaryToHex(buff)
}

func BinaryToBase58(buff2 interface{}) string {
	buff := buff2.([]byte)
	return BinaryToHex(buff)
}

func BinaryToBase64(buff []byte) string {
	return base64.StdEncoding.EncodeToString(buff)
}

func StringToBinary(buff string) []byte {
	return []byte(buff)
}

func Encode(data interface{}) string {
	return data.(string) // stub
}

func Decode(data interface{}) string {
	return data.(string) // stub
}

func IntToBase16(number interface{}) string {
	n := number.(int64)
	return fmt.Sprintf("%x", n)
}

func Rawencode(parameters2 interface{}) string {
	parameters := parameters2.(map[string]interface{})
	keys := make([]string, 0, len(parameters))
	for k := range parameters {
		keys = append(keys, k)
	}
	var outList []string
	for _, key := range keys {
		value := parameters[key]
		if boolVal, ok := value.(bool); ok {
			value = strings.ToLower(fmt.Sprintf("%v", boolVal))
		}
		if IsNumber(value) {
			value = NumberToString(value)
		}
		outList = append(outList, fmt.Sprintf("%s=%v", key, value))
	}
	return strings.Join(outList, "&")
}

func UrlencodeWithArrayRepeat(parameters2 interface{}) string {
	parameters := parameters2.(map[string]interface{})
	var outList []string
	for key, value := range parameters {
		if values, ok := value.([]interface{}); ok {
			for _, item := range values {
				outList = append(outList, fmt.Sprintf("%s=%v", key, item))
			}
		} else {
			if IsNumber(value) {
				value = NumberToString(value)
			}
			value = strings.ReplaceAll(value.(string), ",", "%2C")
			outList = append(outList, fmt.Sprintf("%s=%v", key, value))
		}
	}
	return strings.Join(outList, "&")
}

func UrlencodeNested(parameters2 interface{}) string {
	parameters := parameters2.(map[string]interface{})
	queryString := url.Values{}
	for key, value := range parameters {
		if subDict, ok := value.(map[string]interface{}); ok {
			for subKey, subValue := range subDict {
				finalValue := fmt.Sprintf("%v", subValue)
				// finalValue = strings.ReplaceAll(finalValue, " ", "%20")
				if boolVal, ok := subValue.(bool); ok {
					finalValue = strings.ToLower(fmt.Sprintf("%v", boolVal))
				}
				queryString.Add(fmt.Sprintf("%s[%s]", key, subKey), finalValue)
			}
		} else {
			valueStr := ToString(value)
			// valueStr = strings.ReplaceAll(valueStr, " ", "%20")
			queryString.Add(key, valueStr)
		}
	}
	res := queryString.Encode()
	res = strings.ReplaceAll(res, "+", "%20")
	return res
}

// without sorting
// func (e *Exchange) Urlencode(params ...interface{}) string {
// 	parameters := params[0].(map[string]interface{})
// 	sort := GetArg(params, 1, false).(bool)
// 	var queryString []string
// 	for key, value := range parameters {
// 		encodedKey := url.QueryEscape(key)
// 		finalValue := ""
// 		if IsNumber(value) {
// 			finalValue = NumberToString(value)
// 		} else {
// 			finalValue = ToString(value)
// 		}
// 		if boolVal, ok := value.(bool); ok {
// 			finalValue = strings.ToLower(fmt.Sprintf("%v", boolVal))
// 		}
// 		if strings.ToLower(key) == "timestamp" {
// 			finalValue = strings.ToUpper(url.QueryEscape(finalValue))
// 		} else {
// 			finalValue = url.QueryEscape(finalValue)
// 		}
// 		queryString = append(queryString, fmt.Sprintf("%s=%s", encodedKey, finalValue))
// 	}
// 	return strings.Join(queryString, "&")
// }

func Urlencode(params ...interface{}) string {
	parameters := params[0].(map[string]interface{})
	shouldSort := GetArg(params, 1, false).(bool)

	var keys []string
	for key := range parameters {
		keys = append(keys, key)
	}

	if shouldSort {
		sort.Strings(keys)
	}

	var queryString []string
	for _, key := range keys {
		value := parameters[key]
		encodedKey := url.QueryEscape(key)
		finalValue := ""

		if IsNumber(value) {
			finalValue = NumberToString(value)
		} else {
			finalValue = ToString(value)
		}
		if boolVal, ok := value.(bool); ok {
			finalValue = strings.ToLower(fmt.Sprintf("%v", boolVal))
		}
		if strings.ToLower(key) == "timestamp" {
			finalValue = strings.ToUpper(url.QueryEscape(finalValue))
		} else {
			finalValue = url.QueryEscape(finalValue)
		}
		queryString = append(queryString, fmt.Sprintf("%s=%s", encodedKey, finalValue))
	}

	return strings.Join(queryString, "&")
}

func EncodeURIComponent(str interface{}) string {
	s := str.(string)
	var result bytes.Buffer
	unreserved := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.~"
	for _, symbol := range s {
		if strings.ContainsRune(unreserved, symbol) {
			result.WriteRune(symbol)
		} else {
			result.WriteString(fmt.Sprintf("%%%02X", symbol))
		}
	}
	return result.String()
}

func UrlencodeBase64(s interface{}) string {
	return Base64urlencode(s)
}

func Base64urlencode(s interface{}) string {
	var str string
	if stringVal, ok := s.(string); ok {
		str = StringToBase64(stringVal)
	} else {
		str = base64.StdEncoding.EncodeToString(s.([]byte))
	}
	return strings.TrimRight(strings.ReplaceAll(strings.ReplaceAll(str, "+", "-"), "/", "_"), "=")
}

func stringToCharsArray(str interface{}) interface{} {
	// Convert the input to a string
	inputStr := fmt.Sprintf("%v", str)
	// Create a slice to hold the result
	res := make([]string, len(inputStr))
	// Iterate over each character in the string and add it to the result slice
	for i, ch := range inputStr {
		res[i] = string(ch)
	}
	return res
}

func NumberToString(x interface{}) string {
	switch v := x.(type) {
	case nil:
		return ""
	case float64, float32, int, int64, int32:
		str := fmt.Sprintf("%v", v)
		val := ToFloat64(v)

		// Handle very large numbers (positive exponents)
		if math.Abs(val) >= 1.0 {
			parts := strings.Split(str, "e")
			if len(parts) == 2 {
				// Convert the exponent into an integer
				exponent, _ := strconv.Atoi(parts[1])
				// Split the mantissa into integer and fractional parts
				mantissaParts := strings.Split(parts[0], ".")
				integerPart := mantissaParts[0]
				fractionalPart := ""
				if len(mantissaParts) > 1 {
					fractionalPart = mantissaParts[1]
				}

				// Adjust the number of zeros based on the exponent
				if exponent >= 0 {
					totalDigits := integerPart + fractionalPart
					if exponent >= len(fractionalPart) {
						zerosToAdd := exponent - len(fractionalPart)
						return totalDigits + strings.Repeat("0", zerosToAdd)
					} else {
						return totalDigits[:len(integerPart)+exponent] + "." + totalDigits[len(integerPart)+exponent:]
					}
				}
			}
		}

		// Handle numbers with negative exponents (fractions)
		if math.Abs(val) < 1.0 {
			parts := strings.Split(str, "e-")
			if len(parts) == 2 {
				n := strings.Replace(parts[0], ".", "", -1)
				e, _ := strconv.Atoi(parts[1])
				neg := str[0] == '-'
				if e != 0 {
					// Format the result with leading zeros
					return fmt.Sprintf("%s0.%s%s", map[bool]string{true: "-", false: ""}[neg], strings.Repeat("0", e-1), strings.Replace(n, "-", "", 1))
				}
			}
		}

		// If no scientific notation, return the original string
		return str
	default:
		return fmt.Sprintf("%v", x)
	}
}

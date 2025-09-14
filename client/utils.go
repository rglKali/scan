package client

func EscapeNullHex(s string) string {
	if s == "0x" {
		return "0x0"
	}
	return s
}

func MapSlice[T any, U any](input []T, f func(T) U) []U {
	output := make([]U, len(input))
	for i, v := range input {
		output[i] = f(v)
	}
	return output
}

package piscine

const N = 6

func Compact(ptr *[]string) int {
	Tab := []string{}
	for _, e := range *ptr {
		if e != "" {
			Tab = append(Tab, e)
		}
	}
	*ptr = Tab
	return len(*ptr)
}

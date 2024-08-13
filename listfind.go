package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	cur := l.Head
	for cur != nil {
		if comp(cur.Data, ref) {
			return &cur.Data
		}
		cur = cur.Next
	}
	return &cur.Data
}

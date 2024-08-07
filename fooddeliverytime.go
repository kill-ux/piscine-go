package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	var price food
	switch order {
	case "burger":
		price.preptime = 15
	case "chips":
		price.preptime = 10
	case "nuggets":
		price.preptime = 12
	default:
		return 404
	}
	return price.preptime
}

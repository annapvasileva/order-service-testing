package calculatingcore

type ICalculatingCore interface {
	CalculatePriceFromItems(items []Item) Price
}

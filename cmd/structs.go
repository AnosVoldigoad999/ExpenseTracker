package cmd

type Expense struct {
	ID          int    `json:"id"`
	DATE        string `json:"date"`
	DESCRIPTION string `json:"description"`
	AMOUNT      string `json:"amount"`
	CATEGORY    string `json:"category"`
}

/*type Budget struct {
	MONTH  string `json:"month"`
	BUDGET string `json:"budget"`
}
*/

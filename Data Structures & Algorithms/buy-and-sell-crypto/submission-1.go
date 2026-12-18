func maxProfit(prices []int) int {
	if len(prices) == 1{
		return 0
	}
	profit := 0
	left := 0
	for right:= 1; right < len(prices); right++{
		if prices[right] < prices[left]{
			left = right
		}else{
			profit = max(profit, prices[right] - prices[left])
		}
	}
	return profit
}

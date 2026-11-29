package wc530

import "sort"

// 给你一个 严格递增 的整数数组 positions，其中 positions[i] 是城市 i 在一条直线上的位置，以及一个整数数组 revenue，其中 revenue[i] 是在城市 i 建造普通广告牌所能获得的收益。
//
//同时给你两个整数 gap 和 boost。
//
//你可以在每个城市 最多 建造一个广告牌。任意两个广告牌之间的距离必须 至少 为 gap，其中城市 i 和城市 j 之间的距离为 abs(positions[i] - positions[j])。
//
//你 最多 可以将其中一个建造的广告牌设为 数字广告牌 。在城市 i 的数字广告牌可以获得 boost * revenue[i] 的收益，而不是 revenue[i]，但它与任何其他广告牌之间的距离必须 至少 为 2 * gap。
//
//返回所能获得的 最大 总收益。
//
//如果一个数组的每个元素都 严格大于 它 前一个 元素（如果存在），则称该数组是 严格递增 的。
//
//
//
//示例 1:
//
//输入: positions = [1,5,9], revenue = [2,3,4], gap = 4, boost = 2
//
//输出: 10
//
//解释:
//
//在 positions[2] = 9 建造一个数字广告牌，获得收益 boost * revenue[2] = 2 * 4 = 8。
//其他所有广告牌必须距离它至少 2 * gap = 8：
//positions[2] - positions[1] = 9 - 5 = 4，小于 8，因此不在该城市建广告牌。
//positions[2] - positions[0] = 9 - 1 = 8，可以建造广告牌。
//在 positions[0] = 1 建造一个普通广告牌，获得收益 revenue[0] = 2。
//总收益为 8 + 2 = 10。
//示例 2:
//
//输入: positions = [1,3,5], revenue = [2,6,3], gap = 2, boost = 2
//
//输出: 12
//
//解释:
//
//在 positions[1] = 3 建造一个数字广告牌，获得收益 boost * revenue[1] = 2 * 6 = 12。
//其他所有广告牌必须距离它至少 2 * gap = 4：
//positions[1] - positions[0] = 3 - 1 = 2，小于 4，因此不在该城市建广告牌。
//positions[2] - positions[1] = 5 - 3 = 2，小于 4，因此不在该城市建广告牌。
//总收益为 12，来自这单个广告牌。
//示例 3:
//
//输入: positions = [1,3,5], revenue = [2,3,2], gap = 2, boost = 2
//
//输出: 7
//
//解释:
//
//在所有三个城市都建造普通广告牌，这是允许的，因为不需要数字广告牌：
//positions[1] - positions[0] = 3 - 1 = 2，至少为 gap = 2。
//positions[2] - positions[1] = 5 - 3 = 2，至少为 gap = 2。
//总收益为 2 + 3 + 2 = 7。
//
//
//提示:
//
//1 <= positions.length == revenue.length <= 105
//1 <= positions[i], revenue[i] <= 105
//1 <= gap, boost <= 105
//positions 按严格递增顺序排序

// 错误，没有考虑boost的场景
func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
	n := len(positions)
	dp := make([]int64, n)
	dp[0] = int64(revenue[0])
	for i := 1; i < n; i++ {
		dp[i] = dp[i-1]
		// 找到左边最后一个position[j]<=position[i]-gap
		idx := sort.Search(n, func(j int) bool {
			return positions[j] > positions[i]-gap
		})
		if idx > 0 {
			dp[i] = max(dp[i], dp[idx-1]+int64(revenue[i]))
		} else {
			dp[i] = max(dp[i], int64(revenue[i]))
		}
	}
	return dp[n-1]
}

func maxRevenue2(positions []int, revenue []int, gap int, boost int) int64 {
	n := len(positions)
	dp := make([]int64, n)
	dp[0] = int64(revenue[0])
	for i := 1; i < n; i++ {
		dp[i] = dp[i-1]
		// 找到左边最后一个position[j]<=position[i]-gap
		idx := sort.Search(n, func(j int) bool {
			return positions[j] > positions[i]-gap
		})
		if idx > 0 {
			dp[i] = max(dp[i], dp[idx-1]+int64(revenue[i]))
		} else {
			dp[i] = max(dp[i], int64(revenue[i]))
		}
	}
	dp1 := make([]int64, n)
	dp1[n-1] = int64(revenue[n-1])
	for i := n - 2; i >= 0; i-- {
		dp1[i] = dp1[i+1]
		// 找到右边第一个position[j]>=position[i]+gap
		idx := sort.Search(n, func(j int) bool {
			return positions[j] >= positions[i]+gap
		})
		if idx < n {
			dp1[i] = max(dp1[i], dp1[idx]+int64(revenue[i]))
		} else {
			dp1[i] = max(dp1[i], int64(revenue[i]))
		}
	}
	// 升级
	res := dp[n-1]
	for i := 0; i < n; i++ {
		idx := sort.Search(n, func(j int) bool {
			return positions[j] > positions[i]-2*gap
		})
		var left int64
		if idx > 0 {
			left = dp[idx-1]
		}
		idx = sort.Search(n, func(j int) bool {
			return positions[j] >= positions[i]+2*gap
		})
		var right int64
		if idx < n {
			right = dp1[idx]
		}
		t := int64(boost)*int64(revenue[i]) + left + right
		res = max(res, t)
	}
	return res
}

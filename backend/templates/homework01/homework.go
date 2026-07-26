package homework01

import (
	"fmt"
)

// 1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber(nums []int) int {
	numCountMap := make(map[int]int)
	for _, num := range nums {
		numCountMap[num]++
	}
	fmt.Println("numCountMap= ", &numCountMap)
	for k, v := range numCountMap {
		if v == 1 {
			return k
		}
	}
	return -1
}

// 2. 回文数
// 判断一个整数是否是回文数
func IsPalindrome(x int) bool {
	//数字顺方向与逆方向出现的内容一致
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}
	reversed := 0
	for x > reversed {
		reversed = reversed*10 + x%10
		x = x / 10
	}
	if reversed == x || reversed/10 == x {
		return true
	}
	return false
}

// 3. 有效的括号
// 给定一个只有 '(', ')', '{', '}', '[', ']' 的字符串，判断字符串是否有效
func IsValid(s string) bool {
	// TODO: implement
	stack := []rune{}
	pairs := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}
	//左半入栈,右半判断条件
	for _, ch := range s {
		if left, isRight := pairs[ch]; isRight {
			if len(stack) == 0 {
				return false
			}
			//取出栈顶内容
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if top != left {
				return false
			}
		} else {
			stack = append(stack, ch)
		}
	}
	return len(stack) == 0
}

// 4. 最长公共前缀
// 查找字符串数组中的最长公共前缀
func LongestCommonPrefix(strs []string) string {
	for i := 0; i < len(strs[0]); i++ {
		ch := strs[0][i] // 当前要比较的字符
		for j := 1; j < len(strs); j++ {
			// 如果某个字符串长度不够，或者字符不匹配，直接返回前缀
			if strs[j][i] != ch {
				return strs[0][:i]
			}
		}
	}
	return strs[0]
}

// 5. 加一
// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func PlusOne(digits []int) []int {

	for i := len(digits) - 1; i >= 0; i-- {
		if i == len(digits)-1 {
			digits[len(digits)-1] += 1
		}
		if digits[i]%10 == 0 {
			//当前位置往前进一位
			digits[i] = 0
			digits = make([]int, len(digits)+1)
			digits[0] = 1
		}
	}
	return digits

}

// 6. 删除有序数组中的重复项
// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，返回删除后数组的新长度。
// 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
func RemoveDuplicates(nums []int) int {
	for i := 1; i < len(nums)-1; i++ {
		//邻位比较
		if nums[i] == nums[i-1] {
			nums = append(nums[:i], nums[i+1:]...)
			i = 1
		} else {
			continue
		}
	}
	return len(nums)
}

// 7. 合并区间
// 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组（哪怕只是端点挨着都不行），该数组需恰好覆盖输入中的所有区间。
func Merge(intervals [][]int) [][]int {
	// 如果当前区间的起点 > 最后一个区间的终点 → 无重叠
	//思路，先排序，前面数组的首元素与后面数组的最后元素比较
	merged := [][]int{intervals[0]}
	for i := 1; i < len(intervals); i++ {
		currArr := intervals[i]
		//已经排序，末尾区间的末尾元素既是最大值
		mergedLastArr := merged[len(merged)-1]
		if mergedLastArr[1] < currArr[0] {
			merged = append(merged, currArr)
		} else {
			mergedLastArr[1] = max(currArr[1], mergedLastArr[1])
		}
	}
	return merged
}

// 8. 两数之和
// 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
func TwoSum(nums []int, target int) []int {
	resArr := make([]int, 2)
	for i := 0; i < len(nums); i++ {
		for j := 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				resArr[0] = i
				resArr[1] = j
				return resArr
			}
		}
	}
	return nil
}

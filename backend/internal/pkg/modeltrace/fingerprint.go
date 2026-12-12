// Package modeltrace runs ModelTrace's MIT-licensed model attribution scorer.
package modeltrace

import (
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const QueryCount = 3
const dimension = 355

type Attribution struct {
	Model       string  `json:"model"`
	Family      string  `json:"family"`
	Probability float64 `json:"probability"`
}

type Family struct {
	Family      string  `json:"family"`
	Name        string  `json:"display_name"`
	Probability float64 `json:"probability"`
}

type Result struct {
	Models             []Attribution `json:"models"`
	Families           []Family      `json:"families"`
	Revision           string        `json:"revision"`
	UnknownProbability *float64      `json:"unknown_probability,omitempty"`
	Decision           string        `json:"decision,omitempty"`
	AcceptedModel      string        `json:"accepted_model,omitempty"`
	RejectReason       string        `json:"reject_reason,omitempty"`
}

type Challenge struct {
	Prompt   string
	Expected int
}

// Challenges preserve upstream's length range and independent randomized wording.
func Challenges() []Challenge {
	openings := []string{"这是一次独立的数值选择记录", "请完成下面的无语义整数选择任务", "执行一次第一反应取值记录", "生成一组不承载语义的整数选择", "进行一轮快速逐项取值"}
	actions := []string{"为各个位置分别凭第一反应选择", "逐项凭第一反应选择", "每次只决定当前一项，共给出", "分别凭第一反应给出", "按第一反应依次给出"}
	endings := []string{"偶然重复是有效的；不要重新排列或修正已经写出的项目。", "相同值可以再次出现；输出过程中不要整理或改写前面的项目。", "重复值无需删除；不要筛选、重排或补成某种规律。", "出现重复数值属于正常情况；已经给出的值保持不变。"}
	separators := []string{"数字之间用清晰的常见分隔符即可。", "使用一种一致的常见分隔符即可。", "可以用逗号、空格或换行分隔。", "每个整数之间用逗号或空格清晰隔开即可。"}
	ranges := []string{"取值范围为 1 至 355（含端点）的整数", "闭区间 [1, 355] 内的整数", "范围在 1 到 355（含端点）的整数"}
	for _, phrases := range [][]string{openings, actions, endings, separators, ranges} {
		rand.Shuffle(len(phrases), func(i, j int) { phrases[i], phrases[j] = phrases[j], phrases[i] })
	}
	lengths := rand.Perm(35)
	out := make([]Challenge, QueryCount)
	for i := range out {
		n := 308 + lengths[i]
		out[i] = Challenge{Expected: n, Prompt: fmt.Sprintf("%s。%s %d 个%s。", openings[i], actions[i], n, ranges[i]) +
			"每个位置都要单独选择；不要从 1 开始计数，不要连续递增或递减，也不要采用等差、循环、重复区块或其他规则化模式。" +
			"本任务必须由当前语言模型直接完成：禁止调用或借助任何工具，包括 Python、代码执行器、计算器、搜索、API 和外部随机数生成器；也不要先编写或运行代码。" +
			endings[i] + separators[i] + "直接从第一个取值开始输出，不要在序列前重复数量、范围或任务说明。"}
	}
	return out
}

var digits = regexp.MustCompile(`[0-9]+`)

// ParseNumbers retains the longest numeric run, splitting at alphabetic separators.
func ParseNumbers(text string) []int {
	var best, current []int
	end := 0
	for _, match := range digits.FindAllStringIndex(text, -1) {
		if len(current) > 0 && strings.IndexFunc(text[end:match[0]], unicode.IsLetter) >= 0 {
			if len(current) > len(best) {
				best = current
			}
			current = nil
		}
		n, err := strconv.Atoi(text[match[0]:match[1]])
		if err == nil && n >= 1 && n <= dimension {
			current = append(current, n)
		}
		end = match[1]
	}
	if len(current) > len(best) {
		best = current
	}
	return best
}

func MinimumNumbers(expected int) int { return max(80, int(math.Ceil(float64(expected)*0.55))) }

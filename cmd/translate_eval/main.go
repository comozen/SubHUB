package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/comozen/SubHUB/pkg/translate_eval"
)

func main() {

	compareMode := flag.Bool("compare", false, "对比模式：后面跟两份报告路径，不执行翻译")
	corpusDir := flag.String("corpus", "pkg/translate_eval/corpus", "回归集目录")
	provider := flag.String("provider", "deepseek", "翻译服务商")
	baseUrl := flag.String("base-url", "", "翻译接口地址，需填到 /v1")
	apiKey := flag.String("api-key", "", "翻译 API key")
	model := flag.String("model", "", "翻译模型")
	maxTokens := flag.Int("max-tokens", 32000, "单次调用的输出 token 上限")
	systemPrompt := flag.String("system-prompt", translate_eval.TranslateSystemPrompt, "翻译提示词（默认内置固定提示词）")
	judgeProvider := flag.String("judge-provider", "", "评审服务商，留空则跳过 L2")
	judgeBaseUrl := flag.String("judge-base-url", "", "评审接口地址")
	judgeApiKey := flag.String("judge-api-key", "", "评审 API key")
	judgeModel := flag.String("judge-model", "", "评审模型")
	proxyUrl := flag.String("proxy", "", "HTTP 代理地址")
	dumpDir := flag.String("dump-dir", "", "把每个样本的译文写成 srt 的目录")
	out := flag.String("out", "", "报告输出路径，留空则只打印摘要")
	flag.Parse()

	if *compareMode {
		runCompare()
		return
	}

	if *baseUrl == "" || *model == "" {
		fmt.Fprintln(os.Stderr, "需要 --base-url 和 --model")
		os.Exit(1)
	}

	cases, err := translate_eval.LoadCorpus(*corpusDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "加载语料失败:", err)
		os.Exit(1)
	}
	if len(cases) == 0 {
		fmt.Fprintln(os.Stderr, "语料为空:", *corpusDir)
		os.Exit(1)
	}

	if *dumpDir != "" {
		if err = os.MkdirAll(*dumpDir, 0755); err != nil {
			fmt.Fprintln(os.Stderr, "创建译文目录失败:", err)
			os.Exit(1)
		}
	}

	translator := &translate_eval.LLMClient{
		Provider:    *provider,
		BaseUrl:     *baseUrl,
		APIKey:      *apiKey,
		Model:       *model,
		ProxyUrl:    *proxyUrl,
		Temperature: 0.2,
		MaxTokens:   *maxTokens,
	}

	var judge *translate_eval.LLMClient
	if *judgeProvider != "" && *judgeBaseUrl != "" && *judgeModel != "" {
		judge = &translate_eval.LLMClient{
			Provider:    *judgeProvider,
			BaseUrl:     *judgeBaseUrl,
			APIKey:      *judgeApiKey,
			Model:       *judgeModel,
			ProxyUrl:    *proxyUrl,
			Temperature: 0,
		}
	}

	report := translate_eval.Report{
		Model:       *model,
		GeneratedAt: time.Now(),
		Cases:       make([]translate_eval.CaseReport, 0, len(cases)),
	}
	if judge != nil {
		report.JudgeModel = *judgeModel
	}

	for _, oneCase := range cases {
		fmt.Fprintf(os.Stderr, "翻译 %s (%s, %d cues)...\n", oneCase.ID, oneCase.Difficulty, len(oneCase.Source))

		caseReport := translate_eval.CaseReport{
			ID:         oneCase.ID,
			Tags:       oneCase.Tags,
			Difficulty: oneCase.Difficulty,
		}

		translated, usage, err := translate_eval.Translate(context.Background(), translator, oneCase.Source, *systemPrompt, nil)
		caseReport.Usage = usage
		if err != nil {
			caseReport.Error = err.Error()
			report.Cases = append(report.Cases, caseReport)
			continue
		}

		caseReport.Structural = translate_eval.CheckStructural(oneCase.Source, translated)
		caseReport.Heuristic = translate_eval.CheckHeuristic(translated)

		if *dumpDir != "" {
			dumpPath := filepath.Join(*dumpDir, oneCase.ID+".srt")
			if err = os.WriteFile(dumpPath, []byte(translate_eval.ToSrt(translated)), 0644); err != nil {
				fmt.Fprintln(os.Stderr, "写译文失败:", dumpPath, err)
			}
		}

		if judge != nil {
			judgeResult, err := translate_eval.Judge(context.Background(), judge, oneCase.Source, translated)
			if err != nil {
				caseReport.Error = "judge: " + err.Error()
			} else {
				caseReport.Judge = &judgeResult
			}
		}

		report.Cases = append(report.Cases, caseReport)
	}

	report.Summary = translate_eval.Summarize(report.Cases)

	fmt.Println(report.Text())

	if *out != "" {
		if err = report.Save(*out); err != nil {
			fmt.Fprintln(os.Stderr, "写报告失败:", err)
			os.Exit(1)
		}
		fmt.Println("报告已写入", *out)
	}
}

func runCompare() {

	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "对比模式需要两份报告路径：--compare base.json candidate.json")
		os.Exit(1)
	}

	base, err := translate_eval.LoadReport(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取基线报告失败:", err)
		os.Exit(1)
	}

	candidate, err := translate_eval.LoadReport(flag.Arg(1))
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取对比报告失败:", err)
		os.Exit(1)
	}

	fmt.Print(translate_eval.Compare(base, candidate))
}

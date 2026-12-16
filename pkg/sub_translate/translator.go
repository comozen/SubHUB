package sub_translate

import (
	"context"
	"fmt"

	"github.com/comozen/SubHUB/pkg/translate_eval"
)

// DefaultBatchSize 每批的 cue 数量。推理模型的 reasoning_content 会先占掉输出额度，
// 按实测每条 cue 约 36 个 completion token 计算，500 条一批约 18K，模型漏条概率也明显低于 800 条。
const DefaultBatchSize = 500

// ProgressFunc 每完成一批回调一次，用于异步任务更新进度
type ProgressFunc func(doneCues int)

// StrategyRequest 一次整片翻译请求。公共层（编排/落盘/记录）只依赖它，不感知策略内部。
type StrategyRequest struct {
	Client       *translate_eval.LLMClient
	SourceCues   []translate_eval.Cue
	Brief        *translate_eval.TranslationBrief
	SystemPrompt string
	BatchSize    int
	Progress     ProgressFunc
}

// StrategyResult 翻译结果。Cues 可与源等长同轴（直译），也可不等长/重排（未来精译）。
type StrategyResult struct {
	Cues     []translate_eval.Cue
	Usage    translate_eval.Usage
	Warnings []translate_eval.Violation
}

// Strategy 翻译管线。直译/精译各实现一份。
type Strategy interface {
	Name() string
	Translate(ctx context.Context, req StrategyRequest) (StrategyResult, error)
}

// StrategyByName 按名称取策略；未知或空返回直译。精译管线在此挂接。
func StrategyByName(name string) Strategy {
	switch name {
	case "refined":
		// 预留：精译管线（合并/拆分/场景/agent）尚未实现，降级直译
		return &DirectStrategy{}
	default:
		return &DirectStrategy{}
	}
}

// DirectStrategy 逐条 1:1 翻译，分批发给模型，翻译后做质量校验（仅告警）。
type DirectStrategy struct{}

func (s *DirectStrategy) Name() string { return "direct" }

func (s *DirectStrategy) Translate(ctx context.Context, req StrategyRequest) (StrategyResult, error) {

	batchSize := req.BatchSize
	if batchSize <= 0 {
		batchSize = DefaultBatchSize
	}
	systemPrompt := req.SystemPrompt
	if systemPrompt == "" {
		systemPrompt = translate_eval.TranslateSystemPrompt
	}

	out := make([]translate_eval.Cue, len(req.SourceCues))
	copy(out, req.SourceCues)
	total := translate_eval.Usage{}

	for start := 0; start < len(req.SourceCues); start += batchSize {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return StrategyResult{Usage: total}, ctxErr
		}
		end := start + batchSize
		if end > len(req.SourceCues) {
			end = len(req.SourceCues)
		}

		translated, usage, err := translate_eval.Translate(ctx, req.Client, req.SourceCues[start:end], systemPrompt, req.Brief)
		total = total.Add(usage)
		if err != nil {
			return StrategyResult{Usage: total}, fmt.Errorf("batch %d-%d: %w", start, end, err)
		}

		copy(out[start:end], translated)

		if req.Progress != nil {
			req.Progress(end)
		}
	}

	warnings := translate_eval.ValidateTranslation(req.SourceCues, out, translate_eval.ValidateOptions{})
	return StrategyResult{Cues: out, Usage: total, Warnings: warnings}, nil
}

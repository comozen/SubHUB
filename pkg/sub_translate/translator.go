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

// Translate 分批调用 AI 翻译字幕，brief 为预分析提取的角色/术语表（可为 nil），
// 注入每个批次的用户提示词以解决跨批次译名不一致问题。系统提示词固定为 TranslateSystemPrompt。
func Translate(ctx context.Context, client *translate_eval.LLMClient, cues []translate_eval.Cue, brief *translate_eval.TranslationBrief, batchSize int, onProgress ProgressFunc) ([]translate_eval.Cue, translate_eval.Usage, error) {

	if batchSize <= 0 {
		batchSize = DefaultBatchSize
	}

	out := make([]translate_eval.Cue, len(cues))
	copy(out, cues)
	total := translate_eval.Usage{}

	for start := 0; start < len(cues); start += batchSize {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, total, ctxErr
		}
		end := start + batchSize
		if end > len(cues) {
			end = len(cues)
		}

		translated, usage, err := translate_eval.Translate(ctx, client, cues[start:end], translate_eval.TranslateSystemPrompt, brief)
		total = total.Add(usage)
		if err != nil {
			return nil, total, fmt.Errorf("batch %d-%d: %w", start, end, err)
		}

		copy(out[start:end], translated)

		if onProgress != nil {
			onProgress(end)
		}
	}

	return out, total, nil
}

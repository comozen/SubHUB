package danmaku

import (
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/sirupsen/logrus"
)

// AllSources 返回全部已实现的源（固定顺序，与配置默认顺序一致）。
func AllSources(log *logrus.Logger) []Source {
	return []Source{
		NewTencentSource(log),
		NewBilibiliSource(log),
		NewIqiyiSource(log),
		NewYoukuSource(log),
		NewMgtvSource(log),
	}
}

// EnabledSources 按配置开关与顺序返回启用的源。
func EnabledSources(log *logrus.Logger) []Source {
	all := AllSources(log)
	ds := settings.Get().Danmaku
	if ds == nil {
		return nil
	}
	var out []Source
	for _, cfg := range ds.Sources {
		if !cfg.Enable {
			continue
		}
		for _, s := range all {
			if s.Name() == cfg.Name {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

// SourceByProvider 按 ProviderID 取源（下载时用）。
func SourceByProvider(log *logrus.Logger, providerID string) Source {
	for _, s := range AllSources(log) {
		if s.ProviderID() == providerID {
			return s
		}
	}
	return nil
}
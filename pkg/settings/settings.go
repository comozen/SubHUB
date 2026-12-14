package settings

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/comozen/SubHUB/pkg/strcut_json"
	subFormatterCommon "github.com/comozen/SubHUB/pkg/sub_formatter/common"
)

type Settings struct {
	SpeedDevMode          bool
	configFPath           string
	SchemaVersion         int                    `json:"schema_version"`
	UserInfo              *UserInfo              `json:"user_info"`
	CommonSettings        *CommonSettings        `json:"common_settings"`
	AdvancedSettings      *AdvancedSettings      `json:"advanced_settings"`
	MediaServerSettings   *MediaServerSettings   `json:"media_server_settings"`
	LegacyEmbySettings    *MediaServerSettings   `json:"emby_settings,omitempty"` // 仅用于把老配置迁移到 media_server_settings
	TimelineFixerSettings *TimelineFixerSettings `json:"timeline_fixer_settings"`
	ExperimentalFunction  *ExperimentalFunction  `json:"experimental_function"`
	AiSettings            *AiSettings            `json:"ai_settings"`
	Danmaku               *DanmakuSettings       `json:"danmaku_settings"`
}

func Get(reloadSettings ...bool) *Settings {
	_settingsLocker.Lock()
	defer _settingsLocker.Unlock()

	if _settings == nil {
		_settingsOnce.Do(func() {
			if _configRootPath == "" {
				panic("please call SetConfigRootPath before Get")
			}

			_settings = NewSettings(_configRootPath)
			if isFile(_settings.configFPath) == false {
				err := os.MkdirAll(filepath.Dir(_settings.configFPath), os.ModePerm)
				if err != nil {
					panic("create config dir failed: " + err.Error())
				}
				err = _settings.Save()
				if err != nil {
					panic("Can't Save Config File:" + configName + " Error: " + err.Error())
				}
			} else {
				err := _settings.read()
				if err != nil {
					panic("Can't Read Config File:" + configName + " Error: " + err.Error())
				}
			}
		})

		if len(reloadSettings) >= 1 && reloadSettings[0] == true {
			err := _settings.read()
			if err != nil {
				panic("Can't Read Config File:" + configName + " Error: " + err.Error())
			}
		}
	}

	return _settings
}

func SetFullNewSettings(inSettings *Settings) error {
	_settingsLocker.Lock()
	defer _settingsLocker.Unlock()

	nowConfigFPath := _settings.configFPath
	_settings = inSettings
	_settings.configFPath = nowConfigFPath
	_settings.migrateLegacyMediaServerSettings()
	_settings.migrateSubNameFormatterSchema()
	_settings.Check()

	return _settings.Save()
}

func SetConfigRootPath(configRootPath string) {
	_configRootPath = configRootPath
}

func NewSettings(configRootDirFPath string) *Settings {
	nowConfigFPath := filepath.Join(configRootDirFPath, configName)

	return &Settings{
		configFPath:           nowConfigFPath,
		SchemaVersion:         currentSettingsSchemaVersion,
		UserInfo:              &UserInfo{},
		CommonSettings:        NewCommonSettings(),
		AdvancedSettings:      NewAdvancedSettings(),
		MediaServerSettings:   NewMediaServerSettings(),
		TimelineFixerSettings: NewTimelineFixerSettings(),
		ExperimentalFunction:  NewExperimentalFunction(),
		AiSettings:            NewAiSettings(),
	}
}

func (s *Settings) read() error {
	// 先解到零值结构，字段缺失时才能分辨出旧配置需要迁移
	raw := Settings{}
	err := strcut_json.ToStruct(s.configFPath, &raw)
	if err != nil {
		return err
	}
	raw.configFPath = s.configFPath
	*s = raw

	migratedMediaServer := s.migrateLegacyMediaServerSettings()
	s.ensureDefaults()
	s.TimelineFixerSettings.Check()
	s.MediaServerSettings.Check()
	migratedFormatter := s.migrateSubNameFormatterSchema()

	s.MediaServerSettings.AddressUrl = removeSuffixAddressSlash(s.MediaServerSettings.AddressUrl)
	_, err = url.Parse(s.MediaServerSettings.AddressUrl)
	if err != nil {
		return err
	}

	if migratedMediaServer || migratedFormatter {
		return s.Save()
	}
	return nil
}

func (s *Settings) Save() error {
	s.ensureDefaults()
	s.TimelineFixerSettings.Check()
	s.MediaServerSettings.Check()

	s.MediaServerSettings.AddressUrl = removeSuffixAddressSlash(s.MediaServerSettings.AddressUrl)
	_, err := url.Parse(s.MediaServerSettings.AddressUrl)
	if err != nil {
		return err
	}

	return strcut_json.ToFile(s.configFPath, s)
}

// migrateLegacyMediaServerSettings 老配置只有 emby_settings，读到后转成 media_server_settings 并落盘
func (s *Settings) migrateLegacyMediaServerSettings() bool {
	if s.LegacyEmbySettings == nil {
		return false
	}
	if s.MediaServerSettings == nil || s.MediaServerSettings.IsConfigured() == false {
		legacy := *s.LegacyEmbySettings
		legacy.Kind = MediaServerKindEmby
		s.MediaServerSettings = &legacy
	}
	s.LegacyEmbySettings = nil
	return true
}

// migrateSubNameFormatterSchema 字幕命名格式改号前的配置需要转换：
// 旧编号 0=Emby、1=常规；新编号 0=常规、1=Emby
func (s *Settings) migrateSubNameFormatterSchema() bool {
	if s.SchemaVersion >= currentSettingsSchemaVersion {
		return false
	}
	if s.AdvancedSettings != nil {
		switch s.AdvancedSettings.SubNameFormatter {
		case 0:
			s.AdvancedSettings.SubNameFormatter = int(subFormatterCommon.Emby)
		case 1:
			s.AdvancedSettings.SubNameFormatter = int(subFormatterCommon.Normal)
		}
	}
	s.SchemaVersion = currentSettingsSchemaVersion
	return true
}

func (s *Settings) GetNoPasswordSettings() *Settings {
	nowSettings := NewSettings(_configRootPath)
	err := nowSettings.read()
	if err != nil {
		panic("Can't Read Config File:" + configName + " Error: " + err.Error())
	}
	nowSettings.UserInfo.Password = noPassword4Show
	return nowSettings
}

func (s *Settings) Check() {
	s.ensureDefaults()
	s.TimelineFixerSettings.Check()
	s.MediaServerSettings.Check()

	if s.CommonSettings.Threads <= 0 || s.CommonSettings.Threads > 6 {
		s.CommonSettings.Threads = 6
	}
}

func (s *Settings) ensureDefaults() {
	if s.UserInfo == nil {
		s.UserInfo = &UserInfo{}
	}
	if s.CommonSettings == nil {
		s.CommonSettings = NewCommonSettings()
	}
	if s.AdvancedSettings == nil {
		s.AdvancedSettings = NewAdvancedSettings()
	} else {
		s.AdvancedSettings.ensureDefaults()
	}
	if s.MediaServerSettings == nil {
		s.MediaServerSettings = NewMediaServerSettings()
	}
	if s.TimelineFixerSettings == nil {
		s.TimelineFixerSettings = NewTimelineFixerSettings()
	}
	if s.ExperimentalFunction == nil {
		s.ExperimentalFunction = NewExperimentalFunction()
	}
	if s.AiSettings == nil {
		s.AiSettings = NewAiSettings()
	} else {
		if s.AiSettings.SystemPrompt == "" {
			s.AiSettings.SystemPrompt = DefaultTranslateSystemPrompt
		}
		if s.AiSettings.MaxTokens <= 0 {
			s.AiSettings.MaxTokens = DefaultAiMaxTokens
		}
		if s.AiSettings.BatchSize <= 0 {
			s.AiSettings.BatchSize = DefaultAiBatchSize
		}
		if s.AiSettings.Temperature <= 0 {
			s.AiSettings.Temperature = DefaultAiTemperature
		}
	}
	if s.Danmaku == nil {
		s.Danmaku = NewDanmakuSettings()
	} else {
		s.Danmaku.ensureDefaults()
	}
}

func isDir(path string) bool {
	s, err := os.Stat(path)
	if err != nil {
		return false
	}
	return s.IsDir()
}

func isFile(filePath string) bool {
	s, err := os.Stat(filePath)
	if err != nil {
		return false
	}
	return !s.IsDir()
}

func removeSuffixAddressSlash(orgAddressURLString string) string {
	outString := orgAddressURLString
	for {
		if strings.HasSuffix(outString, "/") == true {
			outString = outString[:len(outString)-1]
		} else {
			break
		}
	}

	return outString
}

var (
	_settings       *Settings
	_settingsLocker sync.Mutex
	_settingsOnce   sync.Once
	_configRootPath string
)

const (
	noPassword4Show = "******"
	configName      = "ChineseSubFinderSettings.json"

	currentSettingsSchemaVersion = 1
)

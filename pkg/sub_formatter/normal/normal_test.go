package normal

import (
	"path/filepath"
	"testing"

	"github.com/WQGroup/logger"

	"github.com/comozen/SubHUB/pkg/types/common"
	"github.com/comozen/SubHUB/pkg/types/language"

	subCommon "github.com/comozen/SubHUB/pkg/sub_formatter/common"
)

func TestFormatter_GetFormatterName(t *testing.T) {
	f := NewFormatter(logger.GetLogger())
	if f.GetFormatterName() != subCommon.FormatterNameString_Normal {
		t.Errorf("GetFormatterName error")
	}
}

func TestFormatter_IsMatchThisFormat(t *testing.T) {

	const fileWithOutExt = "The Boss Baby Family Business (2021) WEBDL-1080p"

	type args struct {
		subName string
	}
	tests := []struct {
		name  string
		args  args
		want  bool
		want1 string
		want2 string
		want3 language.MyLanguage
		want4 string
	}{
		{name: "00", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".ass",
			want3: language.Chinese,
			want4: ""},
		{name: "00-1", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zho.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".ass",
			want3: language.Chinese,
			want4: ""},
		{name: "00-2", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.chi.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".ass",
			want3: language.Chinese,
			want4: ""},

		{name: "01", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh.default.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".default.ass",
			want3: language.Chinese,
			want4: ""},
		{name: "02", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh.forced.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".forced.ass",
			want3: language.Chinese,
			want4: ""},
		{name: "02-1", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh-CN.forced.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".forced.ass",
			want3: language.ChineseSimple,
			want4: ""},
		{name: "02-2", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh-Hans.forced.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".forced.ass",
			want3: language.ChineseSimple,
			want4: ""},
		{name: "02-3", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh-Hant.forced.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".forced.ass",
			want3: language.ChineseTraditional,
			want4: ""},
		{name: "02-4", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh-CN.forced.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".forced.ass",
			want3: language.ChineseSimple,
			want4: ""},
		{name: "02-5", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh-TW.forced.ass"},
			want:  true,
			want1: fileWithOutExt,
			want2: ".forced.ass",
			want3: language.ChineseTraditional,
			want4: ""},
		{name: "03", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.cn.ass"},
			want:  false,
			want1: "",
			want2: "",
			want3: language.Unknown,
			want4: ""},
		{name: "03-1", args: args{subName: "The Boss Baby Family Business (2021) WEBDL-1080p.zh-t.ass"},
			want:  false,
			want1: "",
			want2: "",
			want3: language.Unknown,
			want4: ""},
		// previous method will return
		// fileName:  // (empty)
		// subExt:  ./../../TestData/sub_format_changer/test/movie_org_emby/AAA/AAA.chinese(简英,subhd).ass
		{name: "04-1", args: args{subName: filepath.FromSlash("../../../TestData/sub_format_changer/test/movie_org_emby/AAA/AAA.chinese(简英,subhd).ass")},
			want:  false,
			want1: "",
			want2: "",
			want3: language.Unknown,
			want4: ""},
		{name: "04-2", args: args{subName: filepath.FromSlash("../../../TestData/sub_format_changer/test/movie_org_emby/AAA/AAA.zh.forced.ass")},
			want:  true,
			want1: filepath.FromSlash("../../../TestData/sub_format_changer/test/movie_org_emby/AAA/AAA"),
			want2: ".forced.ass",
			want3: language.Chinese,
			want4: ""},
		{name: "05", args: args{subName: "Movie.2021.en.ass"},
			want:  true,
			want1: "Movie.2021",
			want2: ".ass",
			want3: language.English,
			want4: ""},
		{name: "05-1", args: args{subName: "Movie.2021.ja.ass"},
			want:  true,
			want1: "Movie.2021",
			want2: ".ass",
			want3: language.Japanese,
			want4: ""},
		{name: "05-2", args: args{subName: "Movie.2021.ko.ass"},
			want:  true,
			want1: "Movie.2021",
			want2: ".ass",
			want3: language.Korean,
			want4: ""},
		{name: "05-3", args: args{subName: "Movie.2021.zh-en.ass"},
			want:  true,
			want1: "Movie.2021",
			want2: ".ass",
			want3: language.ChineseSimpleEnglish,
			want4: ""},
		{name: "05-4", args: args{subName: "Movie.2021.zh-ja.forced.srt"},
			want:  true,
			want1: "Movie.2021",
			want2: ".forced.srt",
			want3: language.ChineseSimpleJapanese,
			want4: ""},
		{name: "05-5", args: args{subName: "Movie.2021.zh-ko.ass"},
			want:  true,
			want1: "Movie.2021",
			want2: ".ass",
			want3: language.ChineseSimpleKorean,
			want4: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Formatter{}
			got, got1, got2, got3, got4 := f.IsMatchThisFormat(tt.args.subName)
			if got != tt.want {
				t.Errorf("IsMatchThisFormat() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("IsMatchThisFormat() got1 = %v, want %v", got1, tt.want1)
			}
			if got2 != tt.want2 {
				t.Errorf("IsMatchThisFormat() got2 = %v, want %v", got2, tt.want2)
			}
			if got3 != tt.want3 {
				t.Errorf("IsMatchThisFormat() got3 = %v, want %v", got3, tt.want3)
			}
			if got4 != tt.want4 {
				t.Errorf("IsMatchThisFormat() got4 = %v, want %v", got4, tt.want4)
			}
		})
	}
}

func TestFormatter_GenerateMixSubName(t *testing.T) {

	const videoFileName = "Django Unchained (2012) Bluray-1080p.mp4"
	const videoFileNamePre = "Django Unchained (2012) Bluray-1080p"

	type args struct {
		videoFileName   string
		subExt          string
		subLang         language.MyLanguage
		extraSubPreName string
	}
	tests := []struct {
		name  string
		args  args
		want  string
		want1 string
		want2 string
	}{
		{name: "zh", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.ChineseSimple, extraSubPreName: ""},
			want:  videoFileNamePre + ".zh.ass",
			want1: videoFileNamePre + ".zh.default.ass",
			want2: videoFileNamePre + ".zh.forced.ass"},
		{name: "zh_shooter", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.ChineseSimple, extraSubPreName: "shooter"},
			want:  videoFileNamePre + ".zh.ass",
			want1: videoFileNamePre + ".zh.default.ass",
			want2: videoFileNamePre + ".zh.forced.ass"},
		{name: "zh_shooter2", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.ChineseSimpleEnglish, extraSubPreName: "shooter"},
			want:  videoFileNamePre + ".zh-en.ass",
			want1: videoFileNamePre + ".zh-en.default.ass",
			want2: videoFileNamePre + ".zh-en.forced.ass"},
		{name: "zh_traditional", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.ChineseTraditional, extraSubPreName: ""},
			want:  videoFileNamePre + ".zh.ass",
			want1: videoFileNamePre + ".zh.default.ass",
			want2: videoFileNamePre + ".zh.forced.ass"},
		{name: "zh_neutral", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.Chinese, extraSubPreName: ""},
			want:  videoFileNamePre + ".zh.ass",
			want1: videoFileNamePre + ".zh.default.ass",
			want2: videoFileNamePre + ".zh.forced.ass"},
		{name: "unknown", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.Unknown, extraSubPreName: ""},
			want:  videoFileNamePre + ".zh.ass",
			want1: videoFileNamePre + ".zh.default.ass",
			want2: videoFileNamePre + ".zh.forced.ass"},
		{name: "en", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.English, extraSubPreName: ""},
			want:  videoFileNamePre + ".en.ass",
			want1: videoFileNamePre + ".en.default.ass",
			want2: videoFileNamePre + ".en.forced.ass"},
		{name: "ja", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.Japanese, extraSubPreName: ""},
			want:  videoFileNamePre + ".ja.ass",
			want1: videoFileNamePre + ".ja.default.ass",
			want2: videoFileNamePre + ".ja.forced.ass"},
		{name: "ko", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.Korean, extraSubPreName: ""},
			want:  videoFileNamePre + ".ko.ass",
			want1: videoFileNamePre + ".ko.default.ass",
			want2: videoFileNamePre + ".ko.forced.ass"},
		{name: "zh_en_simple", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.ChineseSimpleEnglish, extraSubPreName: ""},
			want:  videoFileNamePre + ".zh-en.ass",
			want1: videoFileNamePre + ".zh-en.default.ass",
			want2: videoFileNamePre + ".zh-en.forced.ass"},
		{name: "zh_en_trad", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.ChineseTraditionalEnglish, extraSubPreName: ""},
			want:  videoFileNamePre + ".zh-en.ass",
			want1: videoFileNamePre + ".zh-en.default.ass",
			want2: videoFileNamePre + ".zh-en.forced.ass"},
		{name: "zh_ja", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.ChineseSimpleJapanese, extraSubPreName: ""},
			want:  videoFileNamePre + ".zh-ja.ass",
			want1: videoFileNamePre + ".zh-ja.default.ass",
			want2: videoFileNamePre + ".zh-ja.forced.ass"},
		{name: "zh_ko", args: args{videoFileName: videoFileName, subExt: common.SubExtASS, subLang: language.ChineseSimpleKorean, extraSubPreName: ""},
			want:  videoFileNamePre + ".zh-ko.ass",
			want1: videoFileNamePre + ".zh-ko.default.ass",
			want2: videoFileNamePre + ".zh-ko.forced.ass"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Formatter{}
			got, got1, got2 := f.GenerateMixSubName(tt.args.videoFileName, tt.args.subExt, tt.args.subLang, tt.args.extraSubPreName)
			if got != tt.want {
				t.Errorf("GenerateMixSubName() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("GenerateMixSubName() got1 = %v, want %v", got1, tt.want1)
			}
			if got2 != tt.want2 {
				t.Errorf("GenerateMixSubName() got2 = %v, want %v", got2, tt.want2)
			}
		})
	}
}

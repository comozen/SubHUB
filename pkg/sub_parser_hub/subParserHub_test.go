package sub_parser_hub

import (
	"bytes"
	"path/filepath"
	"testing"
	"unicode/utf16"

	"github.com/comozen/SubHUB/pkg/log_helper"
	"github.com/comozen/SubHUB/pkg/logic/sub_parser/ass"
	"github.com/comozen/SubHUB/pkg/logic/sub_parser/srt"
	language2 "github.com/comozen/SubHUB/pkg/types/language"
	"github.com/comozen/SubHUB/pkg/types/subparser"
	"github.com/comozen/SubHUB/pkg/unit_test_helper"
)

func TestSubParserHubIsSubHasChinese(t *testing.T) {

	testRootDir := unit_test_helper.SkipIfTestDataResourceAbsent(t, []string{"sub_parser", "org"}, 3, false)

	type args struct {
		filePath string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{name: "1", args: args{filePath: filepath.Join(testRootDir, "[xunlei]_0_C3A5CUsers5CAdministrator5CDesktop5CThe Boss Baby Family Business_S0E0.ass")}, want: true},
		{name: "2", args: args{filePath: filepath.Join(testRootDir, "Loki - S01E01 - Glorious Purpose WEBDL-1080p Proper.chs[subhd].ass")}, want: true},
		{name: "3", args: args{filePath: filepath.Join(testRootDir, "oslo.2021.1080p.web.h264-naisu.简体&英文.ass")}, want: true},
		{name: "4", args: args{filePath: filepath.Join(testRootDir, "oslo.2021.1080p.web.h264-naisu.繁体&英文.ass")}, want: true},
		{name: "5", args: args{filePath: filepath.Join(testRootDir, "oslo.2021.1080p.web.h264-naisu.繁体.ass")}, want: true},
		{name: "6", args: args{filePath: filepath.Join(testRootDir, "[zimuku]_5_Loki.S01E02.The.Variant.1080p.DSNP.WEB-DL.DDP5.1.Atmos.H.264-CM.chs&eng.srt")}, want: true},
		{name: "7", args: args{filePath: filepath.Join(testRootDir, "[zimuku]_5_Loki.S01E03.Lamentis.1080p.DSNP.WEB-DL.DDP5.1.H.264-TOMMY.chs&eng.srt")}, want: true},
		{name: "8", args: args{filePath: filepath.Join(testRootDir, "苍穹浩瀚 - S02E06 - 范式转换.chinese(简英,xunlei).default.srt")}, want: true},
		{name: "9", args: args{filePath: filepath.Join(testRootDir, "SP-[assrt]_0_Pantheon _S1E3.ass")}, want: true},
	}

	test4Log := log_helper.GetLogger4Tester()
	subParserHub := NewSubParserHub(test4Log, ass.NewParser(test4Log), srt.NewParser(test4Log))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			bFind, subParserFileInfo, err := subParserHub.DetermineFileTypeFromFile(tt.args.filePath)
			if err != nil {
				t.Error("DetermineFileTypeFromFile", tt.args.filePath, err)
				return
			}
			if bFind == false {
				t.Error("DetermineFileTypeFromFile", tt.args.filePath, "not support SubType")
				return
			}
			if got := subParserHub.IsSubHasChinese(subParserFileInfo); got != tt.want {
				t.Errorf("IsSubHasChinese() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDetermineFileTypeFromBytesSupportsUTF16LEASS(t *testing.T) {
	test4Log := log_helper.GetLogger4Tester()
	subParserHub := NewSubParserHub(test4Log, ass.NewParser(test4Log), srt.NewParser(test4Log))

	utf16ASS := encodeUTF16LEWithBOM(
		"[Script Info]\r\n" +
			"Title: Test\r\n" +
			"\r\n" +
			"[Events]\r\n" +
			"Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\r\n" +
			"Dialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,,你好\\NHello\r\n",
	)

	bFind, subFileInfo, err := subParserHub.DetermineFileTypeFromBytes(utf16ASS, ".ass")
	if err != nil {
		t.Fatalf("DetermineFileTypeFromBytes returned error: %v", err)
	}
	if bFind == false || subFileInfo == nil {
		t.Fatal("expected utf16le ass bytes to be detected")
	}
	if len(subFileInfo.DialoguesFilter) == 0 {
		t.Fatal("expected dialogue entries to be parsed")
	}
}

func TestDetermineFileTypeFromBytesFallsBackToOriginalBytes(t *testing.T) {
	test4Log := log_helper.GetLogger4Tester()
	original := encodeUTF16LEWithBOM("fallback bytes should be inspected as-is")
	subParserHub := NewSubParserHub(test4Log, fallbackBytesOnlyParser{expected: original})

	bFind, subFileInfo, err := subParserHub.DetermineFileTypeFromBytes(original, ".srt")
	if err != nil {
		t.Fatalf("DetermineFileTypeFromBytes returned error: %v", err)
	}
	if bFind == false || subFileInfo == nil {
		t.Fatal("expected fallback parser to match original bytes")
	}
}

func TestSubParserHubIsSubHasChineseRejectsFalseChineseLabelWithoutChineseContent(t *testing.T) {
	test4Log := log_helper.GetLogger4Tester()
	subParserHub := NewSubParserHub(test4Log, ass.NewParser(test4Log), srt.NewParser(test4Log))

	fileInfo := &subparser.FileInfo{
		Lang:    language2.ChineseSimple,
		Content: "Hello there\nGeneral Kenobi\n",
		OtherLines: []string{
			"Hello there",
			"General Kenobi",
		},
		DialoguesFilter: []subparser.OneDialogue{
			{Lines: []string{"Hello there"}},
			{Lines: []string{"General Kenobi"}},
		},
	}

	if subParserHub.IsSubHasChinese(fileInfo) {
		t.Fatal("expected false chinese label without chinese content to be rejected")
	}
}

func encodeUTF16LEWithBOM(text string) []byte {
	encoded := utf16.Encode([]rune(text))
	out := bytes.NewBuffer(make([]byte, 0, 2+len(encoded)*2))
	out.Write([]byte{0xFF, 0xFE})
	for _, r := range encoded {
		out.WriteByte(byte(r))
		out.WriteByte(byte(r >> 8))
	}
	return out.Bytes()
}

type fallbackBytesOnlyParser struct {
	expected []byte
}

func (p fallbackBytesOnlyParser) GetParserName() string {
	return "fallback-bytes-only"
}

func (p fallbackBytesOnlyParser) DetermineFileTypeFromFile(filePath string) (bool, *subparser.FileInfo, error) {
	return false, nil, nil
}

func (p fallbackBytesOnlyParser) DetermineFileTypeFromBytes(inBytes []byte, nowExt string) (bool, *subparser.FileInfo, error) {
	if bytes.Equal(inBytes, p.expected) == false {
		return false, nil, nil
	}
	return true, &subparser.FileInfo{Ext: nowExt, Data: inBytes}, nil
}

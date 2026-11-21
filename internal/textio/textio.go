// Package textio 负责文本文件的编码探测与安全落盘。
//
// 设计目标：读进来什么编码，写回去还是什么编码；覆盖前先留一份 .bak，
// 写入走「临时文件 + rename」，断电不会留下半截文件。
package textio

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// Codec 描述一种落盘编码。
type Codec struct {
	Name string
	bom  []byte
	enc  encoding.Encoding
}

var (
	UTF8      = Codec{Name: "UTF-8"}
	UTF8BOM   = Codec{Name: "UTF-8 BOM", bom: []byte{0xEF, 0xBB, 0xBF}}
	UTF16LE   = Codec{Name: "UTF-16 LE", bom: []byte{0xFF, 0xFE}, enc: unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)}
	UTF16BE   = Codec{Name: "UTF-16 BE", bom: []byte{0xFE, 0xFF}, enc: unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM)}
	GB18030   = Codec{Name: "GB18030", enc: simplifiedchinese.GB18030}
	ansiCodec = GB18030 // 旧版（GBK）文件按 GB18030 超集读取
)

// Detect 按 BOM 与 UTF-8 合法性判断编码。
func Detect(data []byte) Codec {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return UTF8BOM
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return UTF16LE
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return UTF16BE
	case utf8.Valid(data):
		return UTF8
	default:
		return ansiCodec
	}
}

// Decode 把字节解码成字符串，并返回识别到的编码。
func Decode(data []byte) (string, Codec, error) {
	codec := Detect(data)
	body := data
	if len(codec.bom) > 0 {
		body = data[len(codec.bom):]
	}
	if codec.enc == nil {
		return string(body), codec, nil
	}
	out, _, err := transform.Bytes(codec.enc.NewDecoder(), body)
	if err != nil {
		return "", codec, fmt.Errorf("按 %s 解码失败: %w", codec.Name, err)
	}
	return string(out), codec, nil
}

// Encode 按指定编码把字符串变成字节（含原有 BOM）。
func Encode(text string, codec Codec) ([]byte, error) {
	var body []byte
	if codec.enc == nil {
		body = []byte(text)
	} else {
		out, _, err := transform.Bytes(codec.enc.NewEncoder(), []byte(text))
		if err != nil {
			return nil, fmt.Errorf("按 %s 编码失败: %w", codec.Name, err)
		}
		body = out
	}
	if len(codec.bom) == 0 {
		return body, nil
	}
	out := make([]byte, 0, len(codec.bom)+len(body))
	out = append(out, codec.bom...)
	return append(out, body...), nil
}

// Read 读取文本文件并返回内容与编码。
func Read(path string) (string, Codec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", UTF8, fmt.Errorf("文件不存在: %s", filepath.Base(path))
		}
		return "", UTF8, fmt.Errorf("无法读取 %s: %w", filepath.Base(path), err)
	}
	text, codec, err := Decode(data)
	if err != nil {
		return "", codec, err
	}
	return text, codec, nil
}

// WriteText 按编码写入文本，保留 .bak 并原子替换。
func WriteText(path, text string, codec Codec) error {
	data, err := Encode(text, codec)
	if err != nil {
		return err
	}
	return WriteAtomic(path, data)
}

// WriteAtomic 先写同目录临时文件，再 rename 覆盖目标。
func WriteAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("无法创建目录: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".frost-*.tmp")
	if err != nil {
		return fmt.Errorf("无法写入临时文件: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}

	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("写入失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("刷新磁盘失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("关闭临时文件失败: %w", err)
	}

	if _, err := os.Stat(path); err == nil {
		if err := copyFile(path, path+".bak"); err != nil {
			os.Remove(tmpName)
			return fmt.Errorf("备份原文件失败: %w", err)
		}
	}

	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("替换文件失败: %w", err)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

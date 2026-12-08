package tensai

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mattn/tensai/encoding/gguf"
)

func TestTensaiLoadError(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "twsnmpfk-tensai-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	dummyModel := filepath.Join(tempDir, "dummy.gguf")
	if err := os.WriteFile(dummyModel, []byte("dummy"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err = NewWithOptions(dummyModel, true)
	if err == nil {
		t.Fatalf("expected error creating TensaiLLM with invalid dummy model, got nil")
	}
}

func TestDetectAcceleration(t *testing.T) {
	accType, accDetail := DetectAccelerationWithOptions(true)
	if accType == "" {
		t.Error("expected acceleration type to be non-empty")
	}
	if accDetail == "" {
		t.Error("expected acceleration detail to be non-empty")
	}
}

func TestBuildGGUFTokenizer(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "twsnmpfk-tokenizer-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Write a mock GGUF file with tokens as string array (elem 8) and types as int32 array (elem 5)
	buf := new(strings.Builder)

	// Header: Magic "GGUF", version 3, nTensors 0, nKV 4
	buf.WriteString("GGUF")
	buf.Write([]byte{3, 0, 0, 0})             // version uint32 = 3
	buf.Write([]byte{0, 0, 0, 0, 0, 0, 0, 0}) // nTensors uint64 = 0
	buf.Write([]byte{4, 0, 0, 0, 0, 0, 0, 0}) // nKV uint64 = 4

	writeStr := func(s string) {
		l := uint64(len(s))
		var b [8]byte
		for i := 0; i < 8; i++ {
			b[i] = byte(l >> (i * 8))
		}
		buf.Write(b[:])
		buf.WriteString(s)
	}

	// 1. tokenizer.ggml.pre = "qwen2" (type 8)
	writeStr("tokenizer.ggml.pre")
	buf.Write([]byte{8, 0, 0, 0}) // type = string (8)
	writeStr("qwen2")

	// 2. tokenizer.ggml.tokens = ["hello", "world", "<|im_end|>"] (type 9 array, elem 8 string)
	writeStr("tokenizer.ggml.tokens")
	buf.Write([]byte{9, 0, 0, 0})             // type = array (9)
	buf.Write([]byte{8, 0, 0, 0})             // elem = string (8)
	buf.Write([]byte{3, 0, 0, 0, 0, 0, 0, 0}) // n = 3
	writeStr("hello")
	writeStr("world")
	writeStr("<|im_end|>")

	// 3. tokenizer.ggml.merges = ["h e", "l l", "o w"] (type 9 array, elem 8 string)
	writeStr("tokenizer.ggml.merges")
	buf.Write([]byte{9, 0, 0, 0})             // type = array (9)
	buf.Write([]byte{8, 0, 0, 0})             // elem = string (8)
	buf.Write([]byte{3, 0, 0, 0, 0, 0, 0, 0}) // n = 3
	writeStr("h e")
	writeStr("l l")
	writeStr("o w")

	// 4. tokenizer.ggml.token_type = [1, 1, 3] (type 9 array, elem 5 int32)
	writeStr("tokenizer.ggml.token_type")
	buf.Write([]byte{9, 0, 0, 0})             // type = array (9)
	buf.Write([]byte{5, 0, 0, 0})             // elem = int32 (5)
	buf.Write([]byte{3, 0, 0, 0, 0, 0, 0, 0}) // n = 3
	buf.Write([]byte{1, 0, 0, 0})             // 1
	buf.Write([]byte{1, 0, 0, 0})             // 1
	buf.Write([]byte{3, 0, 0, 0})             // 3 (control token)

	ggufPath := filepath.Join(tempDir, "mock.gguf")
	if err := os.WriteFile(ggufPath, []byte(buf.String()), 0644); err != nil {
		t.Fatal(err)
	}

	g, err := gguf.Open(ggufPath)
	if err != nil {
		t.Fatalf("gguf.Open failed: %v", err)
	}
	defer g.Close()

	tok, err := buildGGUFTokenizer(g)
	if err != nil {
		t.Fatalf("buildGGUFTokenizer failed: %v", err)
	}
	if tok == nil {
		t.Fatal("expected tokenizer to be non-nil")
	}

	id, ok := tok.ID("<|im_end|>")
	if !ok || id != 2 {
		t.Errorf("expected <|im_end|> token id 2, got id=%d, ok=%v", id, ok)
	}
}

func TestBuildGGUFPlamoTokenizer(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "twsnmpfk-plamo-tokenizer-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	buf := new(strings.Builder)
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		buf.Write(b[:])
	}
	writeU64 := func(v uint64) {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], v)
		buf.Write(b[:])
	}
	writeF32 := func(v float32) {
		writeU32(math.Float32bits(v))
	}
	writeStr := func(s string) {
		writeU64(uint64(len(s)))
		buf.WriteString(s)
	}

	// Header: Magic "GGUF", version 3, nTensors 0, nKV 4
	buf.WriteString("GGUF")
	writeU32(3)
	writeU64(0)
	writeU64(4)

	// 1. tokenizer.ggml.model = "plamo"
	writeStr("tokenizer.ggml.model")
	writeU32(8)
	writeStr("plamo")

	// 2. tokenizer.ggml.tokens = ["<|plamo:bos|>", "hello", "world", <0x00>..<0xFF>]
	tokens := []string{"<|plamo:bos|>", "hello", "world"}
	scores := []float32{0.0, -1.0, -1.0}
	types := []uint32{3, 1, 1}
	for b := 0; b < 256; b++ {
		tokens = append(tokens, string([]byte{'<', '0', 'x', "0123456789ABCDEF"[b>>4], "0123456789ABCDEF"[b&0x0F], '>'}))
		scores = append(scores, -5.0)
		types = append(types, 6)
	}
	writeStr("tokenizer.ggml.tokens")
	writeU32(9)
	writeU32(8)
	writeU64(uint64(len(tokens)))
	for _, tok := range tokens {
		writeStr(tok)
	}

	// 3. tokenizer.ggml.scores
	writeStr("tokenizer.ggml.scores")
	writeU32(9)
	writeU32(6) // float32
	writeU64(uint64(len(scores)))
	for _, s := range scores {
		writeF32(s)
	}

	// 4. tokenizer.ggml.token_type (3=CONTROL, 1=NORMAL, 6=BYTE)
	writeStr("tokenizer.ggml.token_type")
	writeU32(9)
	writeU32(5) // int32
	writeU64(uint64(len(types)))
	for _, tp := range types {
		writeU32(tp)
	}

	ggufPath := filepath.Join(tempDir, "plamo.gguf")
	if err := os.WriteFile(ggufPath, []byte(buf.String()), 0644); err != nil {
		t.Fatal(err)
	}

	g, err := gguf.Open(ggufPath)
	if err != nil {
		t.Fatalf("gguf.Open failed: %v", err)
	}
	defer g.Close()

	tok, err := buildGGUFTokenizer(g)
	if err != nil {
		t.Fatalf("buildGGUFTokenizer failed: %v", err)
	}
	if id, ok := tok.ID("<|plamo:bos|>"); !ok || id != 0 {
		t.Errorf("expected <|plamo:bos|> token id 0, got id=%d, ok=%v", id, ok)
	}
	ids := tok.Encode("hello world")
	if len(ids) == 0 {
		t.Fatal("expected non-empty encoded ids")
	}
	decoded := tok.Decode(ids)
	if decoded != "hello world" {
		t.Errorf("expected decoded %q, got %q", "hello world", decoded)
	}
}

func TestYarnRopeAndFormatPrompt(t *testing.T) {
	m := &qwen{
		cfg: config{
			RopeTheta:    150000,
			YarnFactor:   4.0,
			YarnOrigCtx:  4096,
			YarnBetaFast: 32,
			YarnBetaSlow: 1,
			YarnExact:    true,
		},
		headSz: 4,
		blocks: []qblock{
			{noYarn: false},
			{noYarn: true, ropeTheta: 10000},
		},
	}
	m.initRopeFreqs()

	hYarn := []float32{1, 2, 3, 4}
	hPlain := []float32{1, 2, 3, 4}
	m.rope(hYarn, 10, &m.blocks[0])
	m.rope(hPlain, 10, &m.blocks[1])

	for i := range hYarn {
		if math.IsNaN(float64(hYarn[i])) || math.IsInf(float64(hYarn[i]), 0) {
			t.Fatalf("invalid yarn rope output at %d: %v", i, hYarn[i])
		}
	}
	if hYarn[0] == hPlain[0] && hYarn[1] == hPlain[1] {
		t.Error("expected YaRN and plain RoPE outputs to differ")
	}

	if got := formatPrompt("plamo3", "hello"); got != "hello" {
		t.Errorf("expected plamo3 prompt passthrough, got %q", got)
	}
	if got := formatPrompt("qwen2", "hello"); !strings.Contains(got, "<|im_start|>user\nhello<|im_end|>") {
		t.Errorf("expected ChatML format for qwen2, got %q", got)
	}
}

package tensai

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/mattn/tensai/gpu"
	"github.com/mattn/tensai/tokenizer"
)

// Engine runs autoregressive text generation using tensai with GPU/SIMD/CPU support
type Engine struct {
	model *qwen
	gpu   *gpuQwen
	tok   *tokenizer.Tokenizer
	imEnd int
	eot   int
	rng   *rand.Rand
	mu    sync.Mutex
}

// LoadEngine loads the model from GGUF and attempts to initialize GPU acceleration
func LoadEngine(modelPath string) (*Engine, error) {
	return LoadEngineWithOptions(modelPath, false)
}

// LoadEngineWithOptions loads the model with optional GPU disabling
func LoadEngineWithOptions(modelPath string, noGPU bool) (eng *Engine, err error) {
	defer func() {
		if r := recover(); r != nil {
			eng = nil
			err = fmt.Errorf("panic during model load: %v", r)
		}
	}()

	var useGPU bool
	var dev *gpu.Device
	if !noGPU {
		d, devErr := GetGPUDevice()
		if devErr == nil && d != nil {
			dev = d
			useGPU = true
		}
	}

	// Load 8-bit quantized weights for memory-efficient and fast execution
	model, tok, err := loadQwenGGUF(modelPath, 8, useGPU)
	if err != nil {
		return nil, err
	}

	// PLaMo 3 mixes plain and YaRN RoPE across layers, which the GPU path cannot do yet.
	if useGPU && model.cfg.ModelType == "plamo3" {
		useGPU = false
	}

	imEnd := model.cfg.EOS
	for _, sym := range []string{"<|im_end|>", "<|eot_id|>", "<end_of_turn>", "<|plamo:eos|>", "<|plamo:bos|>", "</s>"} {
		if id, ok := tok.ID(sym); ok {
			imEnd = id
			break
		}
	}
	eot := model.cfg.EOS
	for _, sym := range []string{"<|endoftext|>", "<|eot_id|>", "<|plamo:eos|>", "</s>"} {
		if id, ok := tok.ID(sym); ok {
			eot = id
			break
		}
	}

	engine := &Engine{
		model: model,
		tok:   tok,
		imEnd: imEnd,
		eot:   eot,
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	// Attempt GPU acceleration (WebGPU / Metal / Vulkan / D3D12)
	if useGPU {
		nCtx := model.cfg.MaxPos
		if nCtx <= 0 {
			nCtx = 8192
		}
		kvDim := model.cfg.KVHeads * model.headSz
		if kvDim > 0 && model.cfg.Layers > 0 {
			// Budget up to 2GB for KV caches
			maxCtx := (2 << 30) / (2 * model.cfg.Layers * kvDim * 4)
			if lim := dev.StorageLimit(); lim > 0 {
				if perBuf := int(lim / uint64(kvDim*4)); perBuf > 0 && perBuf < maxCtx {
					maxCtx = perBuf
				}
			}
			if maxCtx > 0 && maxCtx < nCtx {
				nCtx = maxCtx
			}
		}
		if gq, err := newGPUQwen(model, dev, nCtx); err == nil {
			engine.gpu = gq
		}
	}

	return engine, nil
}

func sampleToken(logits []float32, temp float64, topP float64, rng *rand.Rand) int {
	if temp <= 0 {
		bestID := 0
		bestVal := logits[0]
		for i := 1; i < len(logits); i++ {
			if logits[i] > bestVal {
				bestVal = logits[i]
				bestID = i
			}
		}
		return bestID
	}

	var maxLogit float32 = -1e9
	for _, l := range logits {
		if l > maxLogit {
			maxLogit = l
		}
	}

	probs := make([]float64, len(logits))
	var sum float64
	invT := 1.0 / temp
	for i, l := range logits {
		p := math.Exp(float64(l-maxLogit) * invT)
		probs[i] = p
		sum += p
	}

	r := rng.Float64() * sum
	var acc float64
	for i, p := range probs {
		acc += p
		if acc >= r {
			return i
		}
	}
	return len(logits) - 1
}

// GenerateText streams generated tokens
func (e *Engine) GenerateText(ctx context.Context, prompt string, maxTokens int, streamingFunc func(ctx context.Context, chunk []byte) error) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.model.reset()
	if e.gpu != nil {
		e.gpu.reset()
	}

	limit := maxTokens
	if limit <= 0 {
		limit = 512
	}

	formattedPrompt := formatPrompt(e.model.cfg.ModelType, prompt)
	ids := e.tok.Encode(formattedPrompt)
	if len(ids) == 0 {
		ids = e.tok.Encode(prompt)
	}

	// Safety check: ensure prompt tokens fit within model/GPU context capacity
	maxCtxCap := e.model.cfg.MaxPos
	if e.gpu != nil && e.gpu.nCtx < maxCtxCap {
		maxCtxCap = e.gpu.nCtx
	}
	if maxCtxCap <= 0 {
		maxCtxCap = 4096
	}
	availForPrompt := maxCtxCap - limit - 16
	if availForPrompt < 128 {
		availForPrompt = 128
	}
	if len(ids) > availForPrompt {
		// Truncate to fit within context, keeping the tail end of the prompt
		ids = ids[len(ids)-availForPrompt:]
	}

	// Prefill / feed prompt
	var logits []float32
	if e.gpu != nil {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
		logits = e.gpu.prefill(ctx, ids, 0)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	} else {
		for pos, id := range ids {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			default:
			}
			logits = e.model.step(id, pos)
		}
	}

	// Decode loop
	var result strings.Builder
	pos := len(ids)

	for i := 0; i < limit && pos < e.model.cfg.MaxPos-1; i++ {
		select {
		case <-ctx.Done():
			return result.String(), ctx.Err()
		default:
		}

		next := sampleToken(logits, 0.0, 0.9, e.rng)
		if next == e.imEnd || next == e.eot {
			break
		}

		piece := e.tok.Decode([]int{next})
		result.WriteString(piece)

		if streamingFunc != nil {
			if err := streamingFunc(ctx, []byte(piece)); err != nil {
				return result.String(), err
			}
		}

		if e.gpu != nil {
			logits = e.gpu.step(next, pos)
		} else {
			logits = e.model.step(next, pos)
		}
		pos++
	}

	return result.String(), nil
}

func formatPrompt(modelType, prompt string) string {
	const sysPrompt = "You are a helpful network management and IT assistant. Follow the user's instructions and language request carefully."
	switch modelType {
	case "plamo3":
		return prompt
	case "gemma", "gemma2", "gemma3", "gemma4":
		return fmt.Sprintf("<start_of_turn>user\n%s\n\n%s<end_of_turn>\n<start_of_turn>model\n", sysPrompt, prompt)
	case "llama":
		return fmt.Sprintf("<|begin_of_text|><|start_header_id|>system<|end_header_id|>\n\n%s<|eot_id|><|start_header_id|>user<|end_header_id|>\n\n%s<|eot_id|><|start_header_id|>assistant<|end_header_id|>\n\n", sysPrompt, prompt)
	default:
		return fmt.Sprintf("<|im_start|>system\n%s<|im_end|>\n<|im_start|>user\n%s<|im_end|>\n<|im_start|>assistant\n", sysPrompt, prompt)
	}
}

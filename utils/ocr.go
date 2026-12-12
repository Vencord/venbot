package utils

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

type limitedOutput struct {
	buf bytes.Buffer
}

func (out *limitedOutput) Write(p []byte) (int, error) {
	if out.buf.Len()+len(p) > 1<<20 {
		return 0, errors.New("output too large")
	}

	return out.buf.Write(p)
}

func OCR(ctx context.Context, data []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	src, err := DecodeImage(data)
	if err != nil {
		return "", err
	}

	clean, err := EncodePNG(src)
	if err != nil {
		return "", err
	}

	cmd := exec.CommandContext(ctx, "tesseract", "stdin", "stdout", "-l", "eng", "--oem", "1",
		"-c", "tessedit_char_whitelist=0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ$.:/ ",
	)
	cmd.Stdin = bytes.NewReader(clean)
	cmd.Env = []string{"OMP_THREAD_LIMIT=1"}

	var out limitedOutput
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}

	return strings.Join(strings.Fields(out.buf.String()), " "), nil
}

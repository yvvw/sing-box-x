package configgen

import (
	"context"
	"crypto/rand"
	"net/http"
	"os"
	"path/filepath"
)

func Generate(ctx context.Context, cfg *Config) ([]byte, error) {
	return generate(ctx, cfg, nil)
}

func generate(ctx context.Context, cfg *Config, client *http.Client) ([]byte, error) {
	tmpl, err := loadTemplate(cfg.baseDir, cfg.Template)
	if err != nil {
		return nil, err
	}

	subNodes, err := fetchSubscriptions(ctx, cfg, client)
	if err != nil {
		return nil, err
	}

	outbounds, err := buildOutbounds(ctx, cfg, subNodes)
	if err != nil {
		return nil, err
	}

	return renderTemplate(tmpl, newTemplateData(cfg, outbounds))
}

func GenerateFile(ctx context.Context, configPath string) (string, error) {
	cfg, err := Load(configPath)
	if err != nil {
		return "", err
	}

	rendered, err := Generate(ctx, cfg)
	if err != nil {
		return "", err
	}

	outPath, err := outputPath(cfg.Output)
	if err != nil {
		return "", err
	}
	if err := writeConfig(outPath, rendered); err != nil {
		return "", err
	}
	return outPath, nil
}

func writeConfig(path string, data []byte) error {
	info, err := os.Lstat(path)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		info, err = os.Stat(path)
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	mode := os.FileMode(0o644)
	if info != nil {
		if !info.Mode().IsRegular() {
			return &os.PathError{Op: "replace", Path: path, Err: os.ErrInvalid}
		}
		mode = info.Mode().Perm()
	}

	tmp := filepath.Join(filepath.Dir(path), ".sing-box-config-"+rand.Text())
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if info != nil {
		if err := os.Chmod(tmp, mode); err != nil {
			return err
		}
	}
	return os.Rename(tmp, path)
}

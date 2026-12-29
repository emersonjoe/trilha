package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func cmdBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	out := fs.String("o", "", t("flag build -o"))
	if err := fs.Parse(args); err != nil {
		return err
	}
	p, err := findProject()
	if err != nil {
		return err
	}
	if pkg := embeddedPackage(p); pkg != "" {
		return fmt.Errorf(t("embedded no binary"), pkg)
	}
	if _, err := generate(p); err != nil {
		return err
	}
	// The binary embeds public/islands/, so an old bundle would ship silently.
	b, err := findBundle(p.Root)
	if err != nil {
		return err
	}
	if b != nil {
		stale, err := b.check()
		if err != nil {
			return err
		}
		if len(stale) > 0 {
			n, err := b.build(context.Background(), os.Stdout)
			if err != nil {
				return err
			}
			fmt.Printf(t("bundle done"), n, bundleDir)
		}
	}
	if *out == "" {
		*out = filepath.Join("bin", filepath.Base(p.Root))
	}
	*out = exeName(*out)
	if err := os.MkdirAll(filepath.Dir(filepath.Join(p.Root, *out)), 0o755); err != nil {
		return err
	}
	start := time.Now()
	if err := reportWasm(p.Root); err != nil {
		return err
	}
	if _, err := writeManifest(p.Root); err != nil {
		return err
	}
	goArgs := []string{"build", "-trimpath", "-ldflags=-s -w", "-o", *out}
	overlay, err := binaryOverlay(p.Root)
	if err != nil {
		return err
	}
	if overlay != "" {
		defer os.Remove(overlay)
		goArgs = append(goArgs, "-overlay", overlay)
	}
	cmd := exec.Command("go", append(goArgs, ".")...)
	cmd.Dir = p.Root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf(t("build failed"), err)
	}
	fmt.Printf("✓ %s (%s)\n", *out, time.Since(start).Round(time.Millisecond))
	return nil
}

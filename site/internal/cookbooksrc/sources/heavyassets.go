package cookbook

import (
	"io/fs"
	"os"

	"github.com/emersonjoe/trilha"
)

// HeavyMount serves the folder from a disk of the server.
func HeavyMount(cfg *trilha.Config) {
	cfg.Mounts = map[string]fs.FS{"/models": os.DirFS("/srv/game/models")}
}

// HeavyCDN hands out the addresses of a CDN, in production only.
func HeavyCDN(cfg *trilha.Config) {
	cfg.AssetBases = map[string]string{"/models": "https://cdn.example.com/game"}
}

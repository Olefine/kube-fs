package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/olefine/kube-fs/api/external"
)

var files = map[string]string{
	"file":              "content",
	"subdir/other-file": "other-content",
}

type kubeLogsFs struct {
	fs.Inode
}

var _ = (fs.NodeOnAdder)((*kubeLogsFs)(nil))

func (root *kubeLogsFs) OnAdd(ctx context.Context) {
	for name, content := range files {
		dir, base := filepath.Split(name)

		p := &root.Inode

		for _, component := range strings.Split(dir, "/") {
			if len(component) == 0 {
				continue
			}

			ch := p.GetChild(component)
			if ch == nil {
				ch = p.NewPersistentInode(ctx, &fs.Inode{}, fs.StableAttr{Mode: syscall.S_IFDIR})
				p.AddChild(component, ch, true)
			}

			p = ch
		}

		embedder := &fs.MemRegularFile{
			Data: []byte(content),
		}

		child := p.NewPersistentInode(ctx, embedder, fs.StableAttr{})
		p.AddChild(base, child, true)
	}

}

func main() {
	// mntDir, _ := os.MkdirTemp("", "")

	// root := &kubeLogsFs{}

	// _, err := fs.Mount(mntDir, root, &fs.Options{
	// 	MountOptions: fuse.MountOptions{Debug: true},
	// })

	// if err != nil {
	// 	log.Panic(err)
	// }

	kubeConfigFolder := os.Getenv("KUBE_FS_KUBECONFIG_FOLDER")

	if kubeConfigFolder == "" {
		panic("No env(KUBE_FS_KUBECONFIG_FOLDER) set")
	}

	client, err := external.New(kubeConfigFolder)

	if err != nil {
		panic(err)
	}

	client.ListNamespaces()
}

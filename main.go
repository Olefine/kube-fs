package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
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
	mntDir, _ := os.MkdirTemp("", "")

	root := &kubeLogsFs{}

	server, err := fs.Mount(mntDir, root, &fs.Options{
		MountOptions: fuse.MountOptions{Debug: true},
	})

	if err != nil {
		log.Panic(err)
	}

	log.Printf("Mounted on %s", mntDir)
	log.Printf("Unmount by calling 'fusermount -u %s'", mntDir)

	server.Wait()
}

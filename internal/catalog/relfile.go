package catalog

// TEMPORARY stand-in for roadmap steps 2 and 4 (smgr + heap). Bootstrap
// already knows every row it will write, so it packs them into pages in
// memory and writes the whole file once. When you build heap.Insert, replace
// writeRelation with smgr.Create + heap.Insert.

import (
	"errors"
	"fmt"
	"os"

	"github.com/rautNishan/storage/internal/page"
)

// writeRelation creates a NEW relation file containing rows, packed into
// 8 KB pages in order. It fails if the file already exists.
func writeRelation(path string, rows [][]byte) error {
	pages := []*page.Page{page.GetNewPage()}
	for _, row := range rows {
		_, err := pages[len(pages)-1].AddTuple(row)
		if errors.Is(err, page.ErroPageFull) {
			p := page.GetNewPage()
			if _, err := p.AddTuple(row); err != nil {
				return fmt.Errorf("row of %d bytes does not fit in an empty page: %w", len(row), err)
			}
			pages = append(pages, p)
		} else if err != nil {
			return err
		}
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	for _, p := range pages {
		if _, err := f.Write(p.Bytes()); err != nil {
			f.Close()
			return err
		}
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

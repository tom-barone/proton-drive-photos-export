package core

import (
	"context"
	"sync"
	"time"

	"github.com/tom-barone/proton-drive-photos-export/core/ports/out"
)

// batch holds the photos taken in the same second, the only ones whose
// plain names can clash. They are looked up together so that a photo's
// file name never depends on the order downloads happen to run in.
type batch struct {
	jobs []out.Job

	once   sync.Once // guards the lookup that fills the fields below
	metas  map[string]out.FileMeta
	errs   map[string]error
	owners map[string]int // plain name -> number of photos wanting it
}

// batches groups jobs by capture second. Jobs without a capture time
// share one batch.
func batches(jobs []out.Job) map[int64]*batch {
	m := map[int64]*batch{}
	for _, j := range jobs {
		k := j.Taken.Unix()
		if m[k] == nil {
			m[k] = &batch{}
		}
		m[k].jobs = append(m[k].jobs, j)
	}
	return m
}

// lookUp fetches the metadata of every photo in the batch, once.
func (b *batch) lookUp(ctx context.Context, drive out.Drive) {
	b.once.Do(func() {
		b.metas = map[string]out.FileMeta{}
		b.errs = map[string]error{}
		b.owners = map[string]int{}
		for _, j := range b.jobs {
			if _, seen := b.metas[j.LinkID]; seen {
				continue
			}
			meta, err := drive.Stat(ctx, j.LinkID)
			b.metas[j.LinkID] = meta
			if err != nil {
				b.errs[j.LinkID] = err
			} else if meta.Active {
				b.owners[plainName(meta.Name, timestamp(j, meta))]++
			}
		}
	})
}

// unique reports whether only one photo can want the plain name. A
// failed lookup leaves a name unknown, so then nothing is unique.
func (b *batch) unique(plain string) bool {
	return len(b.errs) == 0 && b.owners[plain] == 1
}

func timestamp(j out.Job, meta out.FileMeta) time.Time {
	if j.Taken.IsZero() {
		return meta.Created
	}
	return j.Taken
}

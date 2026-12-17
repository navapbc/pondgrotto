package impl

import (
	"fmt"
	"strconv"
	"sync"
	"testing"

	sq "github.com/Masterminds/squirrel"
	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/testsupport"
	"github.com/neilotoole/slogt"
	"github.com/stretchr/testify/assert"
	"go.uber.org/goleak"
)

func TestLake(t *testing.T) {
	defer goleak.VerifyNone(t)

	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t, slogt.JSON())
	cfg := grotto.Config{
		Port:       12345,
		LockDir:    temps["lock"],
		CatalogDir: temps["cat"],
		DataDir:    temps["data"],
		Logger:     log,
	}
	g := New(cfg)
	err := g.Build()
	if err != nil {
		t.Error(err)
		return
	}
	defer g.Teardown()
	for lk := range 10 {
		gg, err := g.GetLake(fmt.Sprintf("gichigami-%d", lk))
		if err != nil {
			t.Error(err)
			return
		}

		for n := range 3 {
			sql, _, _ := sq.Select(strconv.Itoa(n)).ToSql()
			row, err := gg.QueryRow(sql)
			if err != nil {
				t.Error(err)
				return
			}
			var numnum int64
			row.Scan(&numnum)
			assert.Equal(t, numnum, int64(n))
		}
	}
	testsupport.CleanupTempDirs(temps)

}

func TestLakeParallel(t *testing.T) {
	defer goleak.VerifyNone(t)

	temps := testsupport.MakeTempDirs([]string{"lock", "cat", "data"})
	log := slogt.New(t, slogt.JSON())
	cfg := grotto.Config{
		Port:       12345,
		LockDir:    temps["lock"],
		CatalogDir: temps["cat"],
		DataDir:    temps["data"],
		Logger:     log,
	}
	g := New(cfg)
	err := g.Build()
	if err != nil {
		t.Error(err)
		return
	}
	defer g.Teardown()

	var wg sync.WaitGroup

	for lk := range 10 {
		wg.Add(1)
		go func() {
			gg, err := g.GetLake(fmt.Sprintf("gichigami-%d", lk))
			if err != nil {
				t.Error(err)
				return
			}

			for n := range 3 {
				sql, _, _ := sq.Select(strconv.Itoa(n)).ToSql()
				row, err := gg.QueryRow(sql)
				if err != nil {
					t.Error(err)
					return
				}
				var numnum int64
				row.Scan(&numnum)
				assert.Equal(t, numnum, int64(n))
			}
		}()
	}
	wg.Wait()
	testsupport.CleanupTempDirs(temps)

}

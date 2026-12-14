package impl

import (
	"testing"

	"github.com/navapbc/pondgrotto/grotto"
	"github.com/navapbc/pondgrotto/internal/testsupport"
	"github.com/neilotoole/slogt"
	"github.com/stretchr/testify/assert"
	"go.uber.org/goleak"
)

func TestBuildSucceeds(t *testing.T) {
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
		t.Log(err)
	}
	g.Teardown()
	testsupport.CleanupTempDirs(temps)
	assert.True(t,
		(err == nil),
		"should succeed when the port is not in use",
	)
}

// func TestManyBuilds(t *testing.T) {
// 	for i := range 100 {
// 		before := residentSize().UsedPercent
// 		TestBuildSucceeds(t)
// 		time.Sleep(100 * time.Millisecond)
// 		after := residentSize().UsedPercent
// 		t.Log(after - before)
// 		if i%10 == 0 {
// 			runtime.GC()
// 			time.Sleep(200 * time.Millisecond)
// 		}
// 	}
// }

// func residentSize() *mem.VirtualMemoryStat {
// 	v, _ := mem.VirtualMemory()
// 	// almost every return value is a struct
// 	// fmt.Printf("Total: %v, Free:%v, UsedPercent:%f%%\n", v.Total, v.Free, v.UsedPercent)
// 	return v
// }

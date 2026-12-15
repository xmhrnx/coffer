//go:build demo && memorycheck

package ui

/*
#include <mach/mach.h>

static uint64_t cofferFootprint(void) {
 task_vm_info_data_t info = {0};
 mach_msg_type_number_t count = TASK_VM_INFO_COUNT;
 kern_return_t status = task_info(mach_task_self(), TASK_VM_INFO, (task_info_t)&info, &count);
 if (status != KERN_SUCCESS || count < TASK_VM_INFO_REV1_COUNT) return 0;
 return info.phys_footprint;
}
*/
import "C"

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"
)

// Run only in the isolated sample build. Measure the whole process with
// Apple's physical footprint counter, without profiling real credentials.
func init() {
	demoUnlocked = func(r *Root) { go r.checkMemory() }
}

func (r *Root) checkMemory() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	change := func(fn func()) {
		if err := r.app.RunOnUI(ctx, fn); err != nil {
			log.Fatal(err)
		}
	}
	var peak uint64
	sample := func(phase string, duration time.Duration) {
		var current, high uint64
		for until := time.Now().Add(duration); time.Now().Before(until); {
			time.Sleep(50 * time.Millisecond)
			current = uint64(C.cofferFootprint())
			if current == 0 {
				log.Fatal("task_info failed")
			}
			high = max(high, current)
		}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Printf("%s: peak %.1f MB, settled %.1f MB (Go %.1f MB)\n", phase, float64(high)/1e6, float64(current)/1e6, float64(m.Sys-m.HeapReleased)/1e6)
		peak = max(peak, high)
	}
	sample("unlock", 4*time.Second)
	for i := range 8 {
		change(func() { r.selectApp(r.data.Apps[i%len(r.data.Apps)].ID) })
		sample("switch app", 300*time.Millisecond)
	}
	change(func() { r.settingsDlg.open("") })
	sample("settings", 3*time.Second)
	change(r.settingsDlg.close)
	sample("idle", 13*time.Second)
	change(r.lockNow)
	sample("locked", 13*time.Second)
	if peak > 150_000_000 {
		log.Fatal("physical footprint exceeded 150 MB")
	}
	fmt.Println("macOS memory check passed")
	os.Exit(0)
}

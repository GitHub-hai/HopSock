//go:build windows

package main

import (
	"os"
	"runtime/debug"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modKernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procSetProcessWorkingSetSz  = modKernel32.NewProc("SetProcessWorkingSetSizeEx")
)

const processSetQuota = 0x0100

// trimBackgroundMemory 在窗口隐藏至托盘后裁剪当前进程及所属 WebView2 子进程的空闲工作集。
func trimBackgroundMemory() {
	debug.FreeOSMemory()
	trimProcessWorkingSet(windows.CurrentProcess())

	selfPID := uint32(os.Getpid())
	parentByPID, err := snapshotProcessParents()
	if err != nil {
		return
	}
	for _, pid := range collectDescendantPIDs(selfPID, parentByPID) {
		h, openErr := windows.OpenProcess(processSetQuota, false, pid)
		if openErr != nil {
			continue
		}
		trimProcessWorkingSet(h)
		_ = windows.CloseHandle(h)
	}
}

func trimProcessWorkingSet(h windows.Handle) {
	if h == 0 {
		return
	}
	allMinusOne := ^uintptr(0)
	_, _, _ = procSetProcessWorkingSetSz.Call(
		uintptr(h),
		allMinusOne,
		allMinusOne,
		0,
	)
}

func snapshotProcessParents() (map[uint32]uint32, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = windows.CloseHandle(snap)
	}()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return nil, err
	}

	parentByPID := make(map[uint32]uint32, 128)
	for {
		parentByPID[entry.ProcessID] = entry.ParentProcessID
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return parentByPID, nil
}

func collectDescendantPIDs(rootPID uint32, parentByPID map[uint32]uint32) []uint32 {
	if rootPID == 0 || len(parentByPID) == 0 {
		return nil
	}
	childrenByParent := make(map[uint32][]uint32)
	for pid, ppid := range parentByPID {
		if pid == 0 || pid == ppid {
			continue
		}
		childrenByParent[ppid] = append(childrenByParent[ppid], pid)
	}

	var out []uint32
	visited := map[uint32]bool{rootPID: true}
	queue := []uint32{rootPID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, child := range childrenByParent[cur] {
			if visited[child] {
				continue
			}
			visited[child] = true
			out = append(out, child)
			queue = append(queue, child)
		}
	}
	return out
}

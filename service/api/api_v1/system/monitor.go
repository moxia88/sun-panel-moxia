package system

import (
	"sun-panel/api/api_v1/common/apiData/systemApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sun-panel/lib/monitor"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type MonitorApi struct{}

// Serializes cache-miss sampling so concurrent pollers share one
// 1-second CPU sample instead of each running their own.
var monitorSampleMu sync.Mutex

const cacheSecond = 5

// Disk-state cache keys embed the user-supplied path, so distinct paths
// would grow the cache without bound. Cap the number of disk keys;
// beyond the cap the (5-second) monitor cache is flushed and rebuilt.
const maxDiskCacheKeys = 64

var diskCacheKeys = struct {
	sync.Mutex
	keys map[string]bool
}{keys: map[string]bool{}}

func rememberDiskCacheKey(key string) {
	diskCacheKeys.Lock()
	defer diskCacheKeys.Unlock()
	if diskCacheKeys.keys[key] {
		return
	}
	if len(diskCacheKeys.keys) >= maxDiskCacheKeys {
		global.SystemMonitor.Flush()
		diskCacheKeys.keys = map[string]bool{}
	}
	diskCacheKeys.keys[key] = true
}

// 弃用
func (a *MonitorApi) GetAll(c *gin.Context) {
	if value, ok := global.SystemMonitor.Get("value"); ok {
		apiReturn.SuccessData(c, value)
		return
	}
	apiReturn.Error(c, "failed")
}

func (a *MonitorApi) GetCpuState(c *gin.Context) {
	if v, ok := global.SystemMonitor.Get(global.SystemMonitor_CPU_INFO); ok {
		apiReturn.SuccessData(c, v)
		return
	}
	monitorSampleMu.Lock()
	defer monitorSampleMu.Unlock()
	if v, ok := global.SystemMonitor.Get(global.SystemMonitor_CPU_INFO); ok {
		apiReturn.SuccessData(c, v)
		return
	}
	cpuInfo, err := monitor.GetCPUInfo()

	if err != nil {
		apiReturn.Error(c, "failed")
		return
	}
	// 缓存
	global.SystemMonitor.Set(global.SystemMonitor_CPU_INFO, cpuInfo, cacheSecond*time.Second)
	apiReturn.SuccessData(c, cpuInfo)
}

func (a *MonitorApi) GetMemonyState(c *gin.Context) {
	if v, ok := global.SystemMonitor.Get(global.SystemMonitor_MEMORY_INFO); ok {
		apiReturn.SuccessData(c, v)
		return
	}
	memoryInfo, err := monitor.GetMemoryInfo()

	if err != nil {
		apiReturn.Error(c, "failed")
		return
	}

	// 缓存
	global.SystemMonitor.Set(global.SystemMonitor_MEMORY_INFO, memoryInfo, cacheSecond*time.Second)
	apiReturn.SuccessData(c, memoryInfo)
}

func (a *MonitorApi) GetDiskStateByPath(c *gin.Context) {

	req := systemApiStructs.MonitorGetDiskStateByPathReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	cacheDiskName := global.SystemMonitor_DISK_INFO + req.Path

	if v, ok := global.SystemMonitor.Get(cacheDiskName); ok {
		apiReturn.SuccessData(c, v)
		return
	}

	diskState, err := monitor.GetDiskInfoByPath(req.Path)
	if err != nil {
		apiReturn.Error(c, "failed")
		return
	}

	// 缓存
	rememberDiskCacheKey(cacheDiskName)
	global.SystemMonitor.Set(cacheDiskName, diskState, cacheSecond*time.Second)
	apiReturn.SuccessData(c, diskState)
}

func (a *MonitorApi) GetDiskMountpoints(c *gin.Context) {
	if list, err := monitor.GetDiskMountpoints(); err != nil {
		apiReturn.Error(c, err.Error())
		return
	} else {
		apiReturn.SuccessData(c, list)
	}
}

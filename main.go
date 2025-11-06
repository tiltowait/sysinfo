package main

import (
	"fmt"
	"net"
	"time"

	"golang.org/x/sys/unix"
)

func main() {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// Memory
	if mem, err := getMemory(); err == nil {
		fmt.Printf("Memory:  %s\n", mem)
	}

	// Disk usage (ZFS root)
	if disk, err := getDiskUsage("/"); err == nil {
		fmt.Printf("Disk:    %s\n", disk)
	}

	// Network addresses
	if addrs, err := getInterfaceAddrs("igb0"); err == nil {
		for _, addr := range addrs {
			fmt.Printf("%-8s %s\n", addr.Type+":", addr.Addr)
		}
	}

	// Uptime
	if uptime, err := getUptime(); err == nil {
		fmt.Printf("Uptime:  %s\n", formatDuration(uptime))
	}

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

// Get uptime using kern.boottime sysctl
func getUptime() (time.Duration, error) {
	// tv := &unix.Timeval{}
	tv, err := unix.SysctlTimeval("kern.boottime")
	if err != nil {
		return 0, err
	}
	bootTime := time.Unix(tv.Sec, tv.Usec*1000)
	return time.Since(bootTime), nil
}

// Get memory stats using vm.stats sysctls
func getMemory() (string, error) {
	// Get page size
	pageSize, err := unix.SysctlUint32("hw.pagesize")
	if err != nil {
		return "", err
	}

	// Get page counts
	active, _ := unix.SysctlUint32("vm.stats.vm.v_active_count")
	inactive, _ := unix.SysctlUint32("vm.stats.vm.v_inactive_count")
	wired, _ := unix.SysctlUint32("vm.stats.vm.v_wire_count")
	free, _ := unix.SysctlUint32("vm.stats.vm.v_free_count")
	laundry, _ := unix.SysctlUint32("vm.stats.vm.v_laundry_count")

	// Convert to GB
	toGB := func(pages uint32) float64 {
		return float64(pages*pageSize) / 1024 / 1024 / 1024
	}

	activeGB := toGB(active)
	inactiveGB := toGB(inactive)
	wiredGB := toGB(wired)
	freeGB := toGB(free)
	laundryGB := toGB(laundry)
	usedGB := activeGB + inactiveGB + wiredGB + laundryGB
	totalGB := usedGB + freeGB

	return fmt.Sprintf("%.1fG used / %.1fG total (Active: %.1fG, Inactive: %.1fG, Wired: %.1fG, Free: %.1fG)",
		usedGB, totalGB, activeGB, inactiveGB, wiredGB, freeGB), nil
}

// Get disk usage using statfs
func getDiskUsage(path string) (string, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return "", err
	}

	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bfree * uint64(stat.Bsize)
	used := total - free

	totalGB := float64(total) / 1024 / 1024 / 1024
	usedGB := float64(used) / 1024 / 1024 / 1024
	usedPct := float64(used) / float64(total) * 100

	return fmt.Sprintf("%.1fG used / %.1fG total (%.1f%%)", usedGB, totalGB, usedPct), nil
}

type InterfaceAddr struct {
	Type string
	Addr string
}

// Get interface addresses
func getInterfaceAddrs(ifname string) ([]InterfaceAddr, error) {
	iface, err := net.InterfaceByName(ifname)
	if err != nil {
		return nil, err
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return nil, err
	}

	var result []InterfaceAddr
	for _, addr := range addrs {
		ipnet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}

		if ipv4 := ipnet.IP.To4(); ipv4 != nil {
			result = append(result, InterfaceAddr{Type: "IPv4", Addr: ipv4.String()})
		} else if ipv6 := ipnet.IP.To16(); ipv6 != nil {
			result = append(result, InterfaceAddr{Type: "IPv6", Addr: ipv6.String()})
		}
	}

	return result, nil
}

func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	return fmt.Sprintf("%dh %dm", hours, minutes)
}

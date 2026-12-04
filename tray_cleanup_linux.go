//go:build linux && !android && !server

package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/godbus/dbus/v5"
)

const (
	sniItemPath      = "/StatusNotifierItem"
	sniMenuPath      = "/StatusNotifierMenu"
	sniItemInterface = "org.kde.StatusNotifierItem"
	sniMenuInterface = "com.canonical.dbusmenu"
	dbusPropsIface   = "org.freedesktop.DBus.Properties"
	dbusIntroIface   = "org.freedesktop.DBus.Introspectable"
)

var trayDBusCleanupOnce sync.Once

// cleanupLinuxTrayDBus unexports StatusNotifier objects and releases the bus name
// before GTK tears down so tray hosts cleanly remove the indicator.
func cleanupLinuxTrayDBus() {
	trayDBusCleanupOnce.Do(func() {
		conn, err := dbus.SessionBus()
		if err != nil || conn == nil {
			return
		}
		_ = conn.Export(nil, dbus.ObjectPath(sniItemPath), sniItemInterface)
		_ = conn.Export(nil, dbus.ObjectPath(sniItemPath), dbusPropsIface)
		_ = conn.Export(nil, dbus.ObjectPath(sniItemPath), dbusIntroIface)

		_ = conn.Export(nil, dbus.ObjectPath(sniMenuPath), sniMenuInterface)
		_ = conn.Export(nil, dbus.ObjectPath(sniMenuPath), dbusPropsIface)
		_ = conn.Export(nil, dbus.ObjectPath(sniMenuPath), dbusIntroIface)

		busName := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
		_, _ = conn.ReleaseName(busName)
	})
}

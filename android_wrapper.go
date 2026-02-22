//go:build android

package netbridge

import (
	c "github.com/nogmeer/netbridge/controller"
	"github.com/nogmeer/netbridge/dns"
)

type SocketController interface {
	ProtectFd(int) bool
}

func SetupResolver(controller SocketController, server string) {
	dns.InitDns(server, func(fd uintptr) {
		controller.ProtectFd(int(fd))
	})
}

func ClearResolver() {
	dns.ResetDns()
}

func RegisterSocketDialer(controller SocketController) {
	c.RegisterDialerController(func(fd uintptr) {
		controller.ProtectFd(int(fd))
	})
}

func RegisterSocketListener(controller SocketController) {
	c.RegisterListenerController(func(fd uintptr) {
		controller.ProtectFd(int(fd))
	})
}

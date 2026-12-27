package tests

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/0xfelix/hetzner-dnsapi-proxy/pkg/app"
	"github.com/0xfelix/hetzner-dnsapi-proxy/pkg/config"
	"github.com/0xfelix/hetzner-dnsapi-proxy/tests/libserver"
)

var _ = Describe("Healthcheck", func() {
	var server *httptest.Server

	BeforeEach(func() {
		server, _, _, _ = libserver.NewWithEndpoints("", libserver.DefaultTTL, config.Endpoints{})
	})

	AfterEach(func() {
		server.Close()
	})

	It("should succeed without auth and enabled endpoints", func() {
		Expect(app.Healthcheck(server.Listener.Addr().String())).To(Succeed())
	})

	It("should succeed with a listen address without host", func() {
		addr, ok := server.Listener.Addr().(*net.TCPAddr)
		Expect(ok).To(BeTrue())
		Expect(app.Healthcheck(fmt.Sprintf(":%d", addr.Port))).To(Succeed())
	})

	It("should fail on an unexpected status", func() {
		notFound := httptest.NewServer(http.NotFoundHandler())
		defer notFound.Close()
		Expect(app.Healthcheck(notFound.Listener.Addr().String())).To(MatchError(ContainSubstring("404")))
	})

	It("should fail if the server is down", func() {
		server.Close()
		Expect(app.Healthcheck(server.Listener.Addr().String())).ToNot(Succeed())
	})
})

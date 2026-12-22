package ratelimit

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = DescribeTable("clientKey",
	func(addr, expected string) {
		Expect(clientKey(addr)).To(Equal(expected))
	},
	Entry("IPv4 unchanged", "192.0.2.1", "192.0.2.1"),
	Entry("IPv6 grouped by /64", "2001:db8:1:2:3:4:5:6", "2001:db8:1:2::/64"),
	Entry("IPv6 zone dropped by the prefix", "fe80::1%eth0", "fe80::/64"),
	Entry("IPv4-mapped IPv6 counts as IPv4", "::ffff:192.0.2.1", "192.0.2.1"),
	Entry("non-address unchanged", "a", "a"),
)

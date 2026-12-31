// SPDX-License-Identifier: GPL-2.0
/* Read-only check that this kernel has the struct layout the module was built
 * for. Always refuses to stay loaded (-ENODEV); the result is in the log. */
#include <linux/module.h>
#include <linux/netdevice.h>
#include <linux/skbuff.h>
#include <linux/sched.h>
#include <linux/uaccess.h>
#include <net/sock.h>
#include <net/udp.h>
#include <net/net_namespace.h>

static int bad;
#define CHECK(name, got, want) do { unsigned long g = (unsigned long)(got), w = (unsigned long)(want); \
	if (g != w) bad++; \
	pr_info("layout_check: %-22s %s (got %lu, want %lu)\n", name, g == w ? "ok" : "MISMATCH", g, w); } while (0)

static void setup(struct net_device *dev) { }

static int __init layout_check_init(void)
{
	struct net_device *dev, *lo;
	struct socket *sock = NULL;
	struct sk_buff *skb;
	const char *p = NULL;
	char name[8] = "";

	CHECK("task comm", strncmp(current->comm, "insmod", 6), 0);
	lo = dev_get_by_name(&init_net, "lo");
	if (lo) {
		/* pointer read through a checked copy: a wrong offset cannot crash */
		if (!probe_kernel_read(&p, &lo->dev.kobj.name, sizeof(p)) && p)
			if (probe_kernel_read(name, p, 3)) name[0] = 0;
		CHECK("lo ifindex", lo->ifindex, 1);
		CHECK("lo device name", strcmp(name, "lo"), 0);
		dev_put(lo);
	}
	dev = alloc_netdev(64, "lchk%d", NET_NAME_UNKNOWN, setup);
	if (dev) {
		/* set by the kernel, directly behind rtnl_link_ops */
		CHECK("netdev gso_max_size", dev->gso_max_size, GSO_MAX_SIZE);
		CHECK("netdev gso_max_segs", dev->gso_max_segs, GSO_MAX_SEGS);
		CHECK("netdev num_tx_queues", dev->num_tx_queues, 1);
		CHECK("netdev tx_queue_len", dev->tx_queue_len, 1000);
		free_netdev(dev);
	}
	if (!sock_create_kern(&init_net, AF_INET, SOCK_DGRAM, IPPROTO_UDP, &sock)) {
		CHECK("udp_sock size", sock->sk->sk_prot->obj_size, sizeof(struct udp_sock));
		CHECK("sock protocol", sock->sk->sk_protocol, IPPROTO_UDP);
		CHECK("sock sndtimeo", sock->sk->sk_sndtimeo, MAX_SCHEDULE_TIMEOUT);
		CHECK("sock backpointer", sock->sk->sk_socket, sock);
		sock_release(sock);
	}
	skb = alloc_skb(256, GFP_KERNEL);
	if (skb) {
		CHECK("skb users", refcount_read(&skb->users), 1);
		CHECK("skb data == head", skb->data, skb->head);
		CHECK("skb truesize", skb->truesize, SKB_TRUESIZE(skb_end_offset(skb)));
		kfree_skb(skb);
	}
	pr_info("layout_check: %s, %d mismatches\n", bad ? "DO NOT LOAD" : "all ok", bad);
	return -ENODEV;
}
module_init(layout_check_init);
MODULE_LICENSE("GPL");
MODULE_DESCRIPTION("Read-only struct layout check");

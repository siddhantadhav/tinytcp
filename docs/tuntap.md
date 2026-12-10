# TUN/TAP

## What it is
- A **virtual network interface**, like `eth0` or `wlan0` but with no hardware behind it.
- To the Linux networking stack, it looks like a normal network card.
- Where a real card has a cable or radio, TUN/TAP has a **user-space program**. The program whose file descriptor is attached to the interface acts as the "wire".
- Directions:
  - Kernel **sends** a packet out of the interface → the program **reads** it from its fd.
  - Program **writes** a packet to its fd → the kernel treats it as **received** from the network.
- Two types:
  - **TUN**: point-to-point, layer 3. The program reads/writes **IP packets**.
  - **TAP**: Ethernet, layer 2. The program reads/writes **Ethernet frames** (needs MAC addresses and ARP).

## How to use it
1. Open `/dev/net/tun`. This returns a file descriptor that isn't connected to anything yet.
2. Call the `TUNSETIFF` ioctl on the fd with an interface name (e.g. `tun0`) and flags:
   - `IFF_TUN` or `IFF_TAP`: picks the type
   - `IFF_NO_PI`: don't add the extra 4-byte header to each packet (almost always set)
   - `IFF_MULTI_QUEUE`: optional, allows several fds on one interface
3. That call creates the interface if it doesn't exist, and attaches the fd to it.
4. Bring the interface up and give it an IP address.
5. Read and write packets on the fd.

Creating an interface needs `CAP_NET_ADMIN` (usually root).

## How it works
- Each `open()` of `/dev/net/tun` gives a **new, separate fd** with its own packet queue.
- The fd is **not attached** to any interface at first, so no packets flow.
- `TUNSETIFF` attaches it:
  - If the named interface **doesn't exist**, it's created and the fd becomes its first queue.
  - If it **already exists**, the fd attaches only if allowed (see below).
- **`MULTI_QUEUE` decides how many fds can be attached at once:**
  - Without it: **1 fd** at a time.
  - With it: **up to 256 fds**.
- Attaching to an existing interface only works if:
  - both the interface and the request use `MULTI_QUEUE`, and the other flags (TUN/TAP etc.) match
  - the program has permission (owns the interface, or has `CAP_NET_ADMIN`)
  - otherwise it fails (e.g. "busy" if the interface is single-queue and already in use).
- With several fds attached, **each packet goes to only one fd**. The kernel picks the fd using a hash of the connection (IPs + ports), so one connection always lands on the same fd. Packets are never copied to every fd.

## Reading and writing
- One `read()` = one packet. One `write()` = one packet. It's not a byte stream.
- Kernel → program: packets wait in the fd's queue (first in, first out; about 500 packets by default).
  - Queue empty: `read()` waits (or returns `EAGAIN` if the fd is non-blocking).
  - Queue full because the program is too slow: new packets are dropped.
  - Buffer smaller than the packet: the packet is cut off. Use a buffer of at least the MTU (1500).
- Program → kernel: `write()` hands the packet straight to the kernel. Success only means the kernel took it. A bad packet (wrong checksum etc.) is silently dropped.

## Lifetime
- The interface disappears when its last fd closes, **unless it's made persistent**.
- A persistent interface stays around with no fd attached, and a program can attach to it later.

## Gotcha: addresses
- The IP you give `tun0` (e.g. `10.0.0.1/24`) belongs to **Linux's** network stack.
- Your own stack should use a **different IP on the same subnet** (e.g. `10.0.0.2`).
- Then `ping 10.0.0.2` → the kernel routes it into `tun0` → your program reads it.

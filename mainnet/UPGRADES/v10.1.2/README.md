# Chihuahua v10.1.2

v10.1.2 is a **recommended** release for every `chihuahua-1` node. It is fully compatible with v10.1.1: there is no governance proposal, no upgrade height and no coordination. Each node can be updated on its own, at any time, with a normal restart.

## What changes

- The release binaries are position independent (`-buildmode=pie`, `-static-pie`), with full RELRO. The address the binary is loaded at changes at every start, so an exploit can no longer rely on fixed code addresses.
- OpenTelemetry v1.47.0.

There is no state migration and no change to consensus. `app.toml` and `config.toml` from v10.1.1 keep working.

## How the attack worked, and what changes

On 17 December 2026 an attacker used a flaw in the smart contract engine to try to switch off, in the memory of the nodes, the check that stops a contract from acting on behalf of other accounts. The attack failed, and v10.1.1 fixed the flaw. See the [incident report](../../incidents/2026-12-17.md).

The flaw ([GHSA-v2h8-j899-r676](https://github.com/wasmerio/wasmer/security/advisories/GHSA-v2h8-j899-r676)) let a contract corrupt the native stack of the node process. Corrupting the stack is not enough to take control: the attacker cannot bring their own machine code, so they have to reuse code that is already in the process. The attack did this in three steps:

1. It overwrote return addresses on the stack with the addresses of short instruction sequences inside `chihuahuad`, chained to load registers and make a system call.
2. With that chain it called `mprotect` to make one page of the node's code writable.
3. It changed a single byte in that page, turning the conditional jump of the signer check into an unconditional one.

Every step needs an exact address: of each instruction sequence, of the code page, of the byte to change. Up to v10.1.1 the binary was linked to load at a fixed address, so these addresses were the same on every node, at every start, and could be read from the public release binary. The attacker wrote them into the contract in advance.

From v10.1.2 the binary is position independent, and the kernel loads it at a random address at each start (ASLR). The same addresses are now different on every node and change at every restart:

- A contract with addresses prepared in advance jumps to unmapped memory. The node process stops, the code is not modified.
- To build a working chain the attacker would first need a second flaw, one that reveals where the binary is loaded in that process, and would need it separately for each node.
- A wrong guess cannot be repeated quietly: it stops the node, and the address changes when the node restarts.

The binaries are also linked with full RELRO: the tables the loader fills at start are made read-only before the node runs, so they cannot be used as another place to redirect execution.

## Why this was not already the case

`chihuahuad` is written in Go, and the Go toolchain builds fixed-address executables by default on Linux. For a program made only of Go code this is a reasonable default: Go is memory safe. Array and slice accesses are bounds checked, memory is managed by the garbage collector, there is no pointer arithmetic, and the runtime grows goroutine stacks itself. Ordinary Go code does not let an attacker overwrite a return address, so the first step of the attack has nothing to start from, and where the code is loaded matters little.

A Chihuahua node is not only Go code. Smart contracts are executed by `libwasmvm`, a native library linked into the same process, which compiles each contract to machine code and runs it directly on the CPU. That machine code is produced by a compiler at run time, and none of Go's guarantees apply to it: if the compiler has a bug, the code it emits can write where it should not. This is what happened on 17 December. The flaw was in the code generator of the contract engine, and it corrupted the stack of a process whose other protections assumed that could not happen.

So the fixed load address was safe for the Go part of the node and unsafe for the process as a whole. v10.1.2 builds for the weakest component in the process, not for the language most of it is written in.

## Limits

- ASLR must be enabled in the kernel: `cat /proc/sys/kernel/randomize_va_space` prints `2`, the default on Linux.
- It does not prevent a malicious contract from stopping a node through a flaw of this kind. It turns "works on every node" into "stops the node without effect".
- It is not a substitute for fixing the flaw. Upstream security releases are still applied as they come out.

## Before you start

- Keep the data directory as it is.
- Do not delete or edit `priv_validator_state.json`.
- Never run the same validator key on two machines.

## Install

Use your own service name in place of `chihuahuad`.

```bash
ARCH=amd64   # or arm64
curl -fLO https://github.com/ChihuahuaChain/chihuahua/releases/download/v10.1.2/chihuahuad_linux_$ARCH
curl -fsSL https://github.com/ChihuahuaChain/chihuahua/releases/download/v10.1.2/chihuahuad_sha256.txt | grep "chihuahuad_linux_$ARCH" | sha256sum -c

sudo systemctl stop chihuahuad
```

Stop the node before touching the binary. Do not replace or rename the binary of a running node.

With cosmovisor, the binary goes in the existing `v10.1.0` directory:

```bash
install -m 755 chihuahuad_linux_$ARCH ~/.chihuahuad/cosmovisor/upgrades/v10.1.0/bin/chihuahuad
~/.chihuahuad/cosmovisor/current/bin/chihuahuad version   # v10.1.2
```

Without cosmovisor, replace the binary your service runs:

```bash
install -m 755 chihuahuad_linux_$ARCH "$(which chihuahuad)"
chihuahuad version   # v10.1.2
```

Then start the node:

```bash
sudo systemctl start chihuahuad
journalctl -u chihuahuad -f
```

## Check

The node catches up and signs as before. To confirm the binary is position independent:

```bash
file "$(readlink -f ~/.chihuahuad/cosmovisor/current/bin/chihuahuad)"   # ... static-pie linked
```

## Build from source

```bash
git clone https://github.com/ChihuahuaChain/chihuahua.git
cd chihuahua
git checkout v10.1.2
make install   # Go 1.26.12
```

`make install` builds a dynamically linked binary. The position independent static binary of the release is built with `make build LINK_STATICALLY=true` on Alpine, as in the `Dockerfile`.

## Syncing a new node

Use v10.1.2 from height 26,239,240 on, in place of v10.1.0 and v10.1.1.

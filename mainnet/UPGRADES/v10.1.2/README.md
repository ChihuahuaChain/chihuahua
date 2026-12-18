# Chihuahua v10.1.2

v10.1.2 is a **recommended** release for every `chihuahua-1` node. It is fully compatible with v10.1.1: there is no governance proposal, no upgrade height and no coordination. Each node can be updated on its own, at any time, with a normal restart.

## What changes

- The release binaries are position independent (`-buildmode=pie`, `-static-pie`), with full RELRO. The address the binary is loaded at changes at every start, so an exploit can no longer rely on fixed code addresses.
- OpenTelemetry v1.47.0.

There is no state migration and no change to consensus. `app.toml` and `config.toml` from v10.1.1 keep working.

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

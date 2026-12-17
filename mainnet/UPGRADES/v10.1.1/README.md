# Chihuahua v10.1.1

v10.1.1 is a **required** release for every `chihuahua-1` node. It replaces the v10.1.0 binary in place: there is no governance proposal and no upgrade height. Block production resumes from block **26682171** once more than two thirds of the voting power runs v10.1.1.

## What changes

- CosmWasm: wasmd v0.70.6 and wasmvm v3.0.10.
- CometBFT v0.39.4 with the median time change of v0.38.27 and v0.40.1.
- The mempool rejects transactions whose timeout has already passed.
- iavl v1.2.9, Go 1.26.12 and updated networking libraries.

There is no state migration. `app.toml` and `config.toml` from v10.1.0 keep working.

## Before you start

- **Stop the node, even if it is still running**, and do not start v10.1.0 again.
- Keep the data directory as it is: no rollback, no `unsafe-reset-all`, no snapshot restore.
- Do not delete or edit `priv_validator_state.json`.
- Never run the same validator key on two machines.

## Install

Use your own service name in place of `chihuahuad`.

```bash
sudo systemctl stop chihuahuad

ARCH=amd64   # or arm64
curl -fLO https://github.com/ChihuahuaChain/chihuahua/releases/download/v10.1.1/chihuahuad_linux_$ARCH
curl -fsSL https://github.com/ChihuahuaChain/chihuahua/releases/download/v10.1.1/chihuahuad_sha256.txt | grep "chihuahuad_linux_$ARCH" | sha256sum -c
```

With cosmovisor, the binary goes in the existing `v10.1.0` directory:

```bash
install -m 755 chihuahuad_linux_$ARCH ~/.chihuahuad/cosmovisor/upgrades/v10.1.0/bin/chihuahuad
~/.chihuahuad/cosmovisor/current/bin/chihuahuad version   # v10.1.1
```

Without cosmovisor, replace the binary your service runs:

```bash
install -m 755 chihuahuad_linux_$ARCH "$(which chihuahuad)"
chihuahuad version   # v10.1.1
```

Then start the node:

```bash
sudo systemctl start chihuahuad
journalctl -u chihuahuad -f
```

The first start compiles the contracts again, so it can take a little longer.

## Check

The node executes block 26682171 when it starts. The log line `finalized block` (or `executed block`) for that height must show this app hash:

```
3306C71C586D165DA8EA59343090F0F52AF68D46E9CDBAAD4BD3C5F6093E6AFF
```

If it shows a different one, stop the node and ask in the validators' channel on [Discord](https://discord.gg/chihuahuachain-878201449421619211) before doing anything else.

After that the node waits for the rest of the voting power. This is expected: leave it running.

## Build from source

```bash
git clone https://github.com/ChihuahuaChain/chihuahua.git
cd chihuahua
git checkout v10.1.1
make install   # Go 1.26.12
```

## Syncing a new node

Use v10.1.1 from height 26,239,240 on, in place of v10.1.0.

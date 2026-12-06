# Backup & Restore Guide

Back up and restore Minecraft server worlds safely from the [Web Panel Admin UI](WEB_PANEL.md) or the interactive [Terminal UI](TUI.md). Backups run under a workspace operation lock and stop the server cleanly before archiving so worlds are never captured mid-write.

- [Overview](#overview)
- [Where backups live](#where-backups-live)
- [Creating backups](#creating-backups)
- [Restoring from a backup](#restoring-from-a-backup)
- [Before upgrading a modpack](#before-upgrading-a-modpack)
- [Disaster recovery and off-site copies](#disaster-recovery-and-off-site-copies)
- [Troubleshooting](#troubleshooting)

## Overview

Every backup operation follows a safe sequence:

1. Acquires the workspace kernel lock so concurrent start/stop/restore actions cannot interleave.
2. Stops the running server gracefully (flushing chunks and player data to disk) if it was running.
3. Archives the server's `data/` directory into a timestamped `.tar.gz` file.
4. Restarts the server automatically if it was running beforehand.

## Where Backups Live

In a standalone `mcservers` workspace (`~/minecraft-servers` by default), each server stores its archives inside its own `backups/` directory:

```text
~/minecraft-servers/
└── servers/
    └── <server-name>/
        ├── profile.env
        ├── data/          # World, configs, plugins, mods data
        └── backups/       # Timestamped .tar.gz archives
```

On Kubernetes, backups are created by Kubernetes Jobs and stored on the shared backups PersistentVolumeClaim.

## Creating Backups

### From the Web Panel Admin UI

1. Open `/panel/admin/` and sign in.
2. Go to **Servers** and click **Backup** on the target server (or open the **Backups** tab).
3. Wait for the operation toast to confirm completion. The new `.tar.gz` archive appears immediately and can be downloaded from the **Backups** tab.

### From the Terminal UI (`mcservers`)

1. Launch the TUI with `mcservers`.
2. Select the server with the arrow keys.
3. Press `b` to create a backup. The output modal streams progress and prints the archive path when finished.

## Restoring from a Backup

Restoring replaces the server's current `data/` directory with the selected archive while keeping `profile.env` intact.

### From the Web Panel Admin UI

1. Open `/panel/admin/` → **Backups**.
2. Locate the desired snapshot for the server and click **Restore**.
3. Confirm the action. The panel stops the server if running, extracts the archive cleanly, and starts it back up if it was previously running.

### From the Terminal UI (`mcservers`)

1. Launch `mcservers` and select the server.
2. Open the backup/restore action from the server menu, choose the target archive, and confirm.

## Before Upgrading a Modpack

When official catalog profiles receive an update, `mcservers` prompts you with the `.env` diff and automatically creates a full world backup before applying the new profile revision so you can always roll back if a modpack update causes world issues.

## Disaster Recovery and Off-Site Copies

Keep at least one off-site copy of your important worlds by syncing `~/minecraft-servers/servers/<name>/backups/` (or downloading archives from the Web Panel **Backups** tab) to cloud storage or a NAS (for example with `rclone`, `rsync`, or Time Machine).

To migrate a server to a new host:

1. Install `mcservers` on the new machine and run `mcservers init --accept-eula`.
2. Copy `defaults.env` and `servers/<name>/` (or recreate the server and upload/copy its latest `.tar.gz` backup).
3. Restore the backup and start the server with `mcservers start <name>`.

## Troubleshooting

### Not enough disk space

Large modpacks can produce multi-gigabyte worlds. Check free space in the Web Panel Admin dashboard or with `df -h`, prune old archives from the **Backups** tab, and retry.

### Permission errors on Linux with rootless Podman

`mcservers` automatically maps rootless Podman user namespaces (`keep-id`) and reclaims ownership of `data/` before operations. If you moved files manually as root, `chown` the workspace back to your user before backing up.

# Troubleshooting Guide

This guide helps diagnose and resolve common issues with the minecraft-servers system.

- [Quick diagnosis](#quick-diagnosis)
- [Common issues and solutions](#common-issues-and-solutions)
- [Diagnostic commands](#diagnostic-commands)
- [Getting help](#getting-help)
- [Prevention](#prevention)

## Quick Diagnosis

Run `mcservers doctor` (or validate a custom profile with `mcservers profile validate`) to check your container runtime, workspace, and configuration:

```sh
mcservers doctor
mcservers profile validate <profile>
```

## Common Issues and Solutions

### Docker Issues

#### "Docker daemon is not running"

**Symptoms:**

- Commands fail with "Cannot connect to the Docker daemon"
- `docker info` returns an error

**Solutions:**

1. Start Docker service:

   ```bash
   # Linux
   sudo systemctl start docker

   # macOS
   # Start Docker Desktop application
   ```

2. Add user to docker group (Linux):
   ```bash
   sudo usermod -aG docker $USER
   # Log out and back in for changes to take effect
   ```

#### "Permission denied" with Docker commands

**Symptoms:**

- Docker commands fail with permission errors

**Solutions:**

1. Use `sudo` with Docker commands (not recommended for production)
2. Add user to docker group (Linux):
   ```bash
   sudo usermod -aG docker $USER
   newgrp docker
   ```

### Server Startup Issues

#### Server fails to start with "Port already in use"

**Symptoms:**

- The start fails with `bind: address already in use`
- The error names the mc-router port (25565 by default)

**Solutions:**

Servers publish no port. mc-router holds the only public port, and RCON stays on 25575 inside each container. A conflict means that another process holds the router port.

1. Find the process on the router port:

   ```bash
   lsof -nP -iTCP:25565 -sTCP:LISTEN # macOS
   ss -ltnp 'sport = :25565'         # Linux
   ```

2. Stop that process, or change the router port in `mcservers tui` > Network & Routing.

#### Server shows "starting" health status for too long

**Symptoms:**

- Server health status stays "starting" for more than 10 minutes
- Can't connect to server

**Solutions:**

1. Check server logs:

   ```bash
   docker logs mc-servername
   ```

2. Common causes:
   - **Memory allocation too low**: Increase MEMORY in config
   - **Modpack download failing**: Check CF_PAGE_URL for AUTO_CURSEFORGE servers
   - **Disk space**: Ensure adequate free space (>10GB recommended)
   - **Java version incompatibility**: Some modpacks require specific Java versions

3. For CurseForge modpacks, verify URL:
   ```bash
   curl -I "https://www.curseforge.com/minecraft/modpacks/modpack-name"
   ```

#### Out of Memory errors

**Symptoms:**

- Server crashes with Java heap errors
- Logs show "java.lang.OutOfMemoryError"

**Solutions:**

1. Increase memory allocation:

   ```bash
   # Edit config/modpacks/server-name.env
   MEMORY=8G # Increase from current value
   ```

2. Restart server:

   ```bash
   mcservers restart server-name
   ```

3. Check system memory:

   ```bash
   # Linux
   free -h

   # macOS
   vm_stat
   ```

### Configuration Issues

#### "Invalid server name format"

**Symptoms:**

- add-modpack.sh fails with name validation error

**Solutions:**

- Server names must be lowercase alphanumeric with hyphens only:

  ```bash
  # Valid names
  mcservers create my-server official:vanilla
  mcservers create server-01 official:vanilla
  mcservers create testserver official:vanilla

  # Invalid names
  mcservers create MyServer official:vanilla   # uppercase not allowed
  mcservers create server_01 official:vanilla  # underscores not allowed
  mcservers create server@1 official:vanilla   # special chars not allowed
  ```

#### "Template not found"

**Symptoms:**

- add-modpack.sh fails when using `--modpack` option

**Solutions:**

- Use valid template names:
  ```bash
  # List all available official and local profiles
  mcservers catalog list
  ```

### Backup/Restore Issues

#### Backup fails with "server not running"

**Symptoms:**

- backup.sh exits with error code 3

**Solutions:**

1. Start the server first:

   ```bash
   mcservers start server-name
   ```

2. Wait for server to fully start (check health):

   ```bash
   mcservers tui --dump table
   ```

3. Run a backup from the TUI (`mcservers` → select server → `b`) or the [Web Panel Admin UI](WEB_PANEL.md) (**Backups** tab).

#### Restore fails with "checksum mismatch"

**Symptoms:**

- restore.sh fails with checksum validation error

**Solutions:**

1. Check backup file integrity:

   ```bash
   ls -la backups/server-name/
   ```

2. Verify checksum manually:

   ```bash
   # Check if checksum file exists
   cat backups/server-name/backup-2024-01-01.tar.gz.sha256

   # Verify against actual file
   sha256sum backups/server-name/backup-2024-01-01.tar.gz
   ```

3. If checksum is wrong, the backup may be corrupted
4. Try a different backup or create a new one

#### Restore fails with permission errors

**Symptoms:**

- restore.sh fails when extracting files

**Solutions:**

1. Check directory permissions:

   ```bash
   ls -la servers/server-name/
   ```

2. Fix ownership (if running as root):
   ```bash
   chown -R 1000:1000 servers/server-name/
   ```

### Health Monitoring Issues

#### Health checks show "unhealthy" for running servers

**Symptoms:**

- Server appears running but health check fails

**Solutions:**

1. Check Docker health status:

   ```bash
   docker ps --format "table {{.Names}}\t{{.Status}}"
   docker inspect mc-servername | jq '.[].State.Health'
   ```

2. Check server logs for errors:

   ```bash
   docker logs mc-servername | tail -50
   ```

3. Common causes:
   - **Server not fully started**: Wait longer (large modpacks take 5-10 minutes)
   - **Route not answering**: mc-router is down or the route is stale — check `mcservers tui --dump table` and `docker ps --filter name=router`
   - **Resource constraints**: Check memory, CPU, disk space

#### Auto-restart not working

**Symptoms:**

- Unhealthy servers don't restart automatically

**Solutions:**

1. Check auto-restart daemon is running:

   ```bash
   ps aux | grep auto-restart
   ```

2. Start daemon if not running:

   ```bash
   mcservers logs server-name
   ```

3. Check daemon logs for errors
4. Verify restart-server.sh is executable and working

### Modpack-Specific Issues

#### CurseForge modpack download fails

**Symptoms:**

- Server starts but modpack doesn't download
- Logs show download errors

**Solutions:**

1. Verify CurseForge URL is correct:

   ```bash
   # Check URL format
   grep CF_PAGE_URL config/modpacks/server-name.env
   ```

2. Test URL accessibility:

   ```bash
   curl -I "https://www.curseforge.com/minecraft/modpacks/modpack-name"
   ```

3. Some modpacks require specific Minecraft/Java versions
4. Check server logs for specific error messages

#### Mod conflicts or crashes

**Symptoms:**

- Server starts but crashes during gameplay
- Mod-related errors in logs

**Solutions:**

1. Check server logs for mod errors:

   ```bash
   docker logs mc-servername | grep -i error
   ```

2. Common solutions:
   - **Memory increase**: Large modpacks need more RAM
   - **Java arguments**: Some modpacks need specific JVM flags
   - **Mod compatibility**: Check modpack documentation for known issues

### Performance Issues

#### Server lag/stuttering

**Symptoms:**

- Gameplay is laggy or unresponsive

**Solutions:**

1. Check system resources:

   ```bash
   # CPU usage
   top

   # Memory usage
   free -h

   # Disk I/O
   iostat -x 1
   ```

2. Adjust server settings:
   - Increase MEMORY allocation
   - Reduce view-distance in server.properties
   - Enable/disable specific mods

3. Check for resource conflicts with other servers

#### High CPU usage

**Symptoms:**

- Server process uses excessive CPU

**Solutions:**

1. Check for infinite loops in mods/plugins
2. Reduce tick rate or entity counts
3. Update to latest modpack version
4. Check for malware (rare but possible)

### Network Issues

#### Can't connect from external clients

**Symptoms:**

- Server runs locally but external players can't connect

**Solutions:**

1. Check port forwarding on router/firewall
2. Verify the router entry point is accessible (the only public game port;
   players are then routed by hostname, so the client address must be
   `<server>.<MC_ROUTER_DOMAIN>` — a bare IP:port reaches mc-router, which
   needs the hostname to pick a server):

   ```bash
   # From external machine
   telnet your-server-ip 25565
   ```

3. Check firewall rules:

   ```bash
   # Linux
   sudo ufw status
   sudo iptables -L

   # macOS
   sudo pfctl -s rules
   ```

4. Ensure the server publishes no port (players connect through mc-router):
   ```bash
   docker port mc-servername # prints nothing
   ```

### File System Issues

#### Permission errors

**Symptoms:**

- Container fails with "Permission denied" writing to world or mods directories

**Solutions:**

1. Check Docker/Podman runtime health:

   ```bash
   mcservers doctor
   ```

2. Fix workspace directory permissions if files were copied as root:
   ```bash
   chown -R "$(id -u):$(id -g)" ~/minecraft-servers/servers/
   ```

#### Disk space issues

**Symptoms:**

- Backups fail with "No space left on device"

**Solutions:**

1. Check disk usage:

   ```bash
   df -h
   du -sh servers/ backups/
   ```

2. Clean old backups:

   ```bash
   # List backups by size
   find backups/ -name "*.tar.gz" -exec ls -lh {} \; | sort -k5 -hr

   # Remove old backups (keep last 3)
   ls -t backups/server-name/*.tar.gz | tail -n +4 | xargs rm
   ```

3. Move backups to external storage
4. Increase disk space

### Web Panel Can't Start Servers ("mounts denied")

```text
Error response from daemon: mounts denied:
The path /repo/backups/<server> is not shared from the host and is not known to Docker.
```

The self-hosted panel runs inside Docker and delegates container creation to the host Docker daemon. Always manage the self-hosted panel via `mcservers panel` (or connect the hosted panel to `mcservers serve --daemon`):

```bash
mcservers panel restart
```

which sets `MCPANEL_HOST_ROOT` to your checkout's host path automatically
(or set `MCPANEL_HOST_ROOT=/path/to/minecraft-servers` in `apps/web/.env`).
Details: [apps/web/README.md](../apps/web/README.md#starting-servers-from-the-panel).

## Diagnostic Commands

### System Information

```bash
# System info
uname -a
docker --version
docker compose version

# Resource usage
free -h
df -h
top -n 1
```

### Docker Diagnostics

```bash
# Container status
docker ps -a
docker stats

# Container logs
docker logs mc-servername --tail 100

# Container inspection
docker inspect mc-servername | jq '.[] | {Name: .Name, State: .State, Config: .Config.Env}'
```

### Server-Specific Diagnostics

```bash
# Check server configuration
cat config/modpacks/server-name.env

# Test the router entry point, then confirm the route exists
mcservers tui --dump table
docker ps --filter name=router

# Check server files
ls -la servers/server-name/

# Check backups
ls -la backups/server-name/
```

## Getting Help

If you can't resolve an issue:

1. Run the validation script:

   ```bash
   mcservers doctor
   mcservers profile validate local:<profile-name>
   ```

2. Collect diagnostic information:

   ```bash
   # Create diagnostic bundle
   mcservers tui --dump json > health-status.json
   mcservers tui --dump table > server-list.txt
   docker ps > docker-status.txt
   ```

3. Check the logs:
   - Server logs: `docker logs mc-servername`
   - System logs: `/var/log/syslog` or `/var/log/messages`

4. Review documentation:
   - README.md for setup instructions
   - MONITORING.md for health monitoring
   - Individual modpack documentation in `docs/`

## Prevention

### Regular Maintenance

- Create regular world backups from the [Web Panel Admin UI](WEB_PANEL.md) (**Backups** tab) or TUI (`b`)
- Monitor disk space and RAM usage in the Web Panel Admin dashboard or with `df -h`
- Check server health with `mcservers tui --dump table`
- Keep `mcservers` and official profiles up to date with `mcservers upgrade` and `mcservers catalog sync`

### Monitoring Setup

```bash
# Keep the management API and tunnel running across PC reboots
mcservers serve --daemon --tunnel cloudflare

# Set up log rotation
# Add to /etc/logrotate.d/minecraft
/var/log/minecraft/*.log {
    daily
    rotate 7
    compress
    missingok
    notifempty
}
```

### Backup Strategy

- Daily automated backups for active servers
- Weekly full backups
- Test restore procedures monthly
- Keep 3 rolling backups minimum
- Store backups on separate disk/volume

#!/usr/bin/env bash
# One-time setup of a fresh Ubuntu/Debian VPS for a09f (run as root or with sudo):
#
#   sudo bash deploy/bootstrap-vps.sh
#
# - installs Docker Engine + the compose plugin (Docker's own apt repository)
# - firewall: only SSH in (ufw); the site is reached through Cloudflare Tunnel
# - automatic security updates (unattended-upgrades)
# - a 2 GB swap file when the machine has less than 4 GB of RAM and no swap yet
# - a daily database backup at 03:30 server time (deploy/backup.sh)
# Safe to run again.
set -euo pipefail

if [ "$(id -u)" -ne 0 ]; then echo "Run as root: sudo bash $0" >&2; exit 1; fi
REPO_DIR="$(cd "$(dirname "$0")/.." && pwd)"
TARGET_USER="${SUDO_USER:-root}"

echo "== packages"
export DEBIAN_FRONTEND=noninteractive
apt-get update -y
apt-get install -y ca-certificates curl gnupg ufw unattended-upgrades git

echo "== Docker"
if ! command -v docker >/dev/null; then
	. /etc/os-release
	install -m 0755 -d /etc/apt/keyrings
	curl -fsSL "https://download.docker.com/linux/${ID}/gpg" -o /etc/apt/keyrings/docker.asc
	chmod a+r /etc/apt/keyrings/docker.asc
	echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/${ID} ${VERSION_CODENAME} stable" \
		> /etc/apt/sources.list.d/docker.list
	apt-get update -y
	apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
fi
systemctl enable --now docker
if [ "$TARGET_USER" != "root" ]; then usermod -aG docker "$TARGET_USER"; fi

echo "== firewall (SSH only)"
ufw default deny incoming
ufw default allow outgoing
ufw allow OpenSSH
ufw --force enable

echo "== automatic security updates"
dpkg-reconfigure -f noninteractive unattended-upgrades

echo "== swap"
mem_kb=$(awk '/MemTotal/ {print $2}' /proc/meminfo)
# Only when the machine has no swap at all (Ubuntu images often come with /swap.img).
if [ "$mem_kb" -lt 4000000 ] && [ -z "$(swapon --show --noheadings)" ]; then
	fallocate -l 2G /swapfile
	chmod 600 /swapfile
	mkswap /swapfile
	swapon /swapfile
	grep -q '^/swapfile' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi

echo "== daily backup (03:30)"
cat > /etc/cron.d/a09f-backup <<CRON
30 3 * * * root bash ${REPO_DIR}/deploy/backup.sh >> /var/log/a09f-backup.log 2>&1
CRON
chmod 644 /etc/cron.d/a09f-backup

echo
echo "Done. Note: Docker publishes ports past ufw, so compose.prod.yml publishes none."
[ "$TARGET_USER" != "root" ] && echo "Log out and in again so '$TARGET_USER' can use docker without sudo."
echo "Next: deploy/DEPLOY.md, step 3."

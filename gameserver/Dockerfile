# Headless Unity dedicated server image.
#
# Inputs (build context = ./gameserver/):
#   build/    The Linux x86_64 dedicated-server build produced by Unity.
#             See ../docs/server-build.md for the manual Unity steps.
#             Expected layout (default Unity output):
#               build/PropHuntServer.x86_64
#               build/PropHuntServer_Data/...
#               build/UnityPlayer.so   (or equivalent runtime library)
#
# Build via the wrapper:
#   ./build.sh /path/to/unity/output/dir
# or directly:
#   docker build -t prophunt-gameserver:dev .
#
# Multi-stage so we can change base image / strip later without losing the
# clear separation between "the binary" and "the runtime."

# ---------- stage 1: stage the binary into a clean tree ----------
FROM ubuntu:22.04 AS stage
WORKDIR /stage
COPY build/ ./

# ---------- stage 2: minimal runtime ----------
FROM ubuntu:22.04
RUN apt-get update \
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
        ca-certificates \
        libgcc-s1 \
        libstdc++6 \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --system --uid 1001 --user-group --shell /usr/sbin/nologin gameserver

WORKDIR /opt/gameserver
COPY --from=stage --chown=gameserver:gameserver /stage/ ./

USER gameserver
EXPOSE 7777/udp

# Unity dedicated server entrypoint. The binary name is taken from the env
# var so the same image works regardless of what Unity named the .x86_64
# file. Defaults match docs/server-build.md.
ENV PROPHUNT_SERVER_BIN=PropHuntServer.x86_64

# Anti-cheat telemetry pipeline (Phase 10). Empty defaults — set them in
# Helm values / docker-compose / Agones GameServer template:
#   TELEMETRY_URL=http://telemetry-svc.prophunt.svc.cluster.local:8085
#   TELEMETRY_INGEST_KEY=<shared secret matching telemetry-svc>
# When either is empty AntiCheatTelemetry degrades to log-only.
ENV TELEMETRY_URL=""
ENV TELEMETRY_INGEST_KEY=""

ENTRYPOINT ["/bin/sh", "-c", "exec ./${PROPHUNT_SERVER_BIN} -batchmode -nographics -logFile /dev/stdout"]

# The VHS image with git, which bfc needs. record.sh builds and runs it.
FROM ghcr.io/charmbracelet/vhs:v2.0.0
RUN apt-get update \
 && apt-get install -y --no-install-recommends git ca-certificates \
 && rm -rf /var/lib/apt/lists/*

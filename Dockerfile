# Built by GoReleaser, which puts the binary for each platform under its
# TARGETPLATFORM directory. headless-shell rather than distroless: logging in
# to TrainingPeaks drives a real Chrome.
FROM chromedp/headless-shell:stable

ARG TARGETPLATFORM

# tini reaps the Chrome processes a login leaves behind.
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tini \
    && rm -rf /var/lib/apt/lists/*

# Mount a volume at /data to keep the token and OAuth grants across runs.
ENV CHROME_PATH=/headless-shell/headless-shell \
    SESSION_FILE=/data/session.json \
    OAUTH_FILE=/data/oauth.json \
    HOST=0.0.0.0

# No CMD: like the binary, the image serves stdio unless given `sse`.
ENTRYPOINT ["/usr/bin/tini", "-s", "--", "/usr/bin/trainingpeaks-mcp"]

COPY $TARGETPLATFORM/trainingpeaks-mcp /usr/bin/

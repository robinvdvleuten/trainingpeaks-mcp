# Built by GoReleaser, which puts the statically-linked binary for each
# platform under its TARGETPLATFORM directory. Distroless static keeps the
# image tiny (~2 MB) with CA certificates and no browser/shell bloat.
FROM gcr.io/distroless/static-debian12

ARG TARGETPLATFORM

# Mount a volume at /data to persist the rotated TrainingPeaks session cookie
# and OAuth refresh grants across restarts.
ENV SESSION_FILE=/data/session.json \
    OAUTH_FILE=/data/oauth.json \
    HOST=0.0.0.0

# No CMD: like the binary, the image serves stdio unless given `http`.
ENTRYPOINT ["/trainingpeaks-mcp"]

COPY $TARGETPLATFORM/trainingpeaks-mcp /trainingpeaks-mcp

# The serve container. The binary is built beforehand (CI, or `CGO_ENABLED=0 go build -o vps-mcp .`), because the same
# file also runs on the host as the agent. install.sh builds this image on the VPS.
FROM gcr.io/distroless/static-debian12:nonroot
COPY vps-mcp /usr/local/bin/vps-mcp
# sessions.json; an empty named volume takes over this owner
COPY --chown=nonroot:nonroot data /data
EXPOSE 8091
USER nonroot
CMD ["vps-mcp", "serve"]

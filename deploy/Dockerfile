# The game server and the client that it serves, both built by make deploy.
FROM gcr.io/distroless/static-debian12:nonroot
COPY gunsurvival /gunsurvival
COPY static /static
ENTRYPOINT ["/gunsurvival", "-static", "/static"]

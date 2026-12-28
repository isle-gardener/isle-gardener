FROM docker.io/library/golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa
RUN apk add --no-cache git openssh-client gcc musl-dev
RUN adduser -D -u 1000 dev
USER dev
RUN go install golang.org/x/tools/gopls@v0.25.0
FROM alpine:3.24
# Upgrade the packages of the base image: a tag such as alpine:3.24 can lag
# behind the security fixes in the Alpine repository.
RUN apk --no-cache upgrade && apk --no-cache add ca-certificates bash

ARG TARGETOS
ARG TARGETARCH

ADD "bin/${TARGETOS}_${TARGETARCH}/provider" /usr/local/bin/provider

ENV USER_ID=65532

# The Terraform provider is compiled into the provider binary and runs
# in-process (no-fork), so the image has no Terraform CLI or provider binary.

USER ${USER_ID}
EXPOSE 8080

ENTRYPOINT ["provider"]

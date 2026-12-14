FROM golang:1.27.1-trixie

RUN apt-get update && apt-get install -y --no-install-recommends \
    kitty xvfb xauth xdotool libgl1-mesa-dri fonts-dejavu-core \
    python3 python3-pil xfonts-base && rm -rf /var/lib/apt/lists/*
ENV GOTOOLCHAIN=local GOFLAGS=-buildvcs=false HOME=/tmp/home \
    LIBGL_ALWAYS_SOFTWARE=1 LANG=C.UTF-8
# Only dependency manifests are present while the build has network access.
WORKDIR /deps
COPY before/ ./before/
COPY after/ ./after/
RUN (cd before && go mod download all) && (cd after && go mod download all)
ARG RUN_UID
RUN if ! getent passwd "$RUN_UID" >/dev/null; then useradd -u "$RUN_UID" -d /tmp/home reviewer; fi
COPY capture.py /runner/capture.py
ENV GOPROXY=off HOME=/tmp/review-home
WORKDIR /tmp
ENTRYPOINT ["python3", "/runner/capture.py"]

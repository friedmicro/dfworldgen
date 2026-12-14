# Change this to debian slim if you are building this yourself
FROM docker.friedmicro-lab.org/base-slim

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    xvfb \
    x11-utils \
    x11-apps \
    xdotool \
    imagemagick \
    bzip2 \
    libsdl2-2.0-0 \
    libsdl2-image-2.0-0 \
    libsdl2-ttf-2.0-0 \
    libsdl2-net-2.0-0 \
    libgl1 \
    libglu1-mesa \
    libstdc++6 \
    libgcc-s1 \
    libfontconfig1 \
    libx11-6 \
    libxcursor1 \
    libxrandr2 \
    libxinerama1 \
    libxi6 \
    libxkbcommon0 \
    libasound2 \
    libglib2.0-0 \
    ca-certificates \
    locales \
    python3 \
    && rm -rf /var/lib/apt/lists/*

ENV LANG=C.UTF-8

WORKDIR /app

# Version of DF you want pulled from a webserver; the below link is private to my internal network
ADD http://venom-artifacts.s3.friedmicro-lab.org/dfworldgen/deps/df_53_17_linux.tar.bz2 /tmp/df.tar.bz2
RUN cd /app && tar xjf /tmp/df.tar.bz2 && rm /tmp/*.bz2 && ls -la /app

# Custom presets; if you want more worldgen types this is where you would add them
COPY presets/world_gen.txt /opt/dfworldgen/presets/world_gen.txt

# Copy the parser so we get something from the generated text files for viewing.
# This creates a JSON output that can be read by external tooling.
COPY parse_world.py /usr/local/bin/parse_world.py
RUN chmod +x /usr/local/bin/parse_world.py

# Entrypoint: start Xvfb and route subcommands.
#   render  -> one headless -gen + parse -> /data  (the k8s Job entrypoint, default)
#   gen/df/shell/shot -> the interactive/debug subcommands (original behavior)
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
COPY render-entrypoint.sh /usr/local/bin/render-entrypoint.sh
COPY pool-count.sh /usr/local/bin/pool-count.sh
RUN chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/render-entrypoint.sh /usr/local/bin/pool-count.sh
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]

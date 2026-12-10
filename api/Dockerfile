FROM docker.friedmicro-lab.org/base-slim
ARG ARTIFACT_PREFIX=""
ADD http://venom-artifacts.s3.friedmicro-lab.org/${ARTIFACT_PREFIX}dfworldgen-catalog/api/artifact.tar.gz /artifact.tar.gz
RUN tar xzf /artifact.tar.gz -C / && rm /artifact.tar.gz && mv /dfworldgencatalog /usr/local/bin/dfworldgencatalog
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/dfworldgencatalog"]

FROM eclipse-temurin:25-jdk AS build
WORKDIR /build
ADD https://piston-data.mojang.com/v1/objects/61082a6d523bb729ae1e775a0c3c74bdee576c27/server.jar /build/server.jar
ADD https://maven.fabricmc.net/net/fabricmc/fabric-loader/0.20.1/fabric-loader-0.20.1.jar /build/loader.jar
ADD https://maven.fabricmc.net/net/fabricmc/sponge-mixin/0.17.5+mixin.0.8.7/sponge-mixin-0.17.5+mixin.0.8.7.jar /build/mixin.jar
ADD https://maven.fabricmc.net/net/fabricmc/fabric-api/fabric-api/0.169.3+26.4/fabric-api-0.169.3+26.4.jar /build/fabric-api.jar
ADD --checksum=sha256:fee2a4e4671e6eb259698990bb52aa86ff0c9add2416f842146c9b6b595a79ba https://cdn.modrinth.com/data/TQTTVgYE/versions/njLz4gX0/fabric-carpet-26.4%2Bv261209.jar /build/carpet.jar
RUN echo '61082a6d523bb729ae1e775a0c3c74bdee576c27  server.jar' | sha1sum -c - && \
    jar xf server.jar META-INF/versions META-INF/libraries && \
    jar xf fabric-api.jar META-INF/jars
COPY fabric/src/main /build/src
RUN mkdir /classes /out && \
    classpath="loader.jar:mixin.jar:carpet.jar:$(find META-INF -name '*.jar' | paste -sd ':' -)" && \
    javac --release 25 -proc:none -cp "$classpath" -d /classes $(find src/java -name '*.java') && \
    jar --create --file /out/minecraft-friend.jar -C /classes . -C src/resources .

FROM itzg/minecraft-server:java25@sha256:5942d0405e80b59d1116455587bbf5cfbc6d200bcb0d708e608eff5e89505867
ENV TYPE=FABRIC FABRIC_LOADER_VERSION=0.20.1 SYNC_SKIP_NEWER_IN_DESTINATION=false
COPY --from=build --chown=1000:1000 --chmod=0644 /out/minecraft-friend.jar /mods/minecraft-friend.jar
COPY --from=build --chown=1000:1000 --chmod=0644 /build/fabric-api.jar /mods/fabric-api.jar
COPY --from=build --chown=1000:1000 --chmod=0644 /build/carpet.jar /mods/carpet.jar
RUN chmod 0755 /mods

# gpg -> gpg-agent -> gnupg-pkcs11-scd -> libkmsp11 -> Cloud KMS. The private key
# stays in the HSM. A container keeps the runner's socket-activated gpg-agent out
# of the scdaemon routing.

FROM ubuntu:24.04@sha256:73b999393d07f2bf65a40373778a44dc9a6d54ad7718d29247d8ff9413c4d6a8

ARG LIBKMSP11_VERSION=1.9
ARG LIBKMSP11_SHA256=5397f965073cd5d1e2c43e5148f102f31a7c835902f97eb41c7c9c0f1b876a40

# A job that can sign builds this image, so it runs no apt, which parses a mirror's answer before
# checking it. A server error also shows as "digest mismatch": re-run first. For new pins, run
# `apt-get update --snapshot <date>`, then `apt-cache show --no-all-versions --snapshot <date> <package>`.
ARG UBUNTU_SNAPSHOT=https://snapshot.ubuntu.com/ubuntu/20261203T025905Z
ADD --checksum=sha256:6feae1120bdccd6ed2c8895b965f83868e6d9bbe02ea95a37c1546ac86608364 \
    ${UBUNTU_SNAPSHOT}/pool/main/c/ca-certificates/ca-certificates_20261130ubuntu0.24.04.1_all.deb /tmp/debs/
ADD --checksum=sha256:3f3c8bd4d0f2660d798e61beb9b90eda5a848bfba4cf9ee25b3311de19ca6d35 \
    ${UBUNTU_SNAPSHOT}/pool/universe/g/gnupg-pkcs11-scd/gnupg-pkcs11-scd_0.10.0-3build2_amd64.deb /tmp/debs/
ADD --checksum=sha256:34a775d73a2fe9b6e9205668e39954fe0c1e5c046b1a30c307c7d1e6e22cd1a7 \
    ${UBUNTU_SNAPSHOT}/pool/main/g/gnupg2/gpg_2.4.4-2ubuntu17.6_amd64.deb /tmp/debs/
ADD --checksum=sha256:7b6778c1d297a4d4e889005917a0b9996a24d704e2e79d52be65b5d1f6b651ce \
    ${UBUNTU_SNAPSHOT}/pool/main/g/gnupg2/gpg-agent_2.4.4-2ubuntu17.6_amd64.deb /tmp/debs/
ADD --checksum=sha256:59d35df3b5d7e6dd8235c39c56f8008d1380275765d1a10343e5b9be185e2b7a \
    ${UBUNTU_SNAPSHOT}/pool/main/g/gnupg2/gpgconf_2.4.4-2ubuntu17.6_amd64.deb /tmp/debs/
ADD --checksum=sha256:c487f784e2e013a15fa39d689c9db3d9d26debf14b62761842abaf277d080519 \
    ${UBUNTU_SNAPSHOT}/pool/main/p/pkcs11-helper/libpkcs11-helper1t64_1.29.0-2.1build2_amd64.deb /tmp/debs/
ADD --checksum=sha256:563977a16df03b611f5239cc1e9a0426e86479fcc616b5c9e200ea32063119e5 \
    ${UBUNTU_SNAPSHOT}/pool/main/r/readline/libreadline8t64_8.2-4build1_amd64.deb /tmp/debs/
ADD --checksum=sha256:37f8c86a04ede6f07344b78c1d8f49c5af06ceafd74f92f35e9db9275bef9ea4 \
    ${UBUNTU_SNAPSHOT}/pool/main/s/sqlite3/libsqlite3-0_3.45.1-1ubuntu2.12_amd64.deb /tmp/debs/
ADD --checksum=sha256:613feb6d98ad1d1b11738063dd075c4d1695295f4fe62e6b28ea020bedb534cd \
    ${UBUNTU_SNAPSHOT}/pool/main/o/openssl/openssl_3.0.13-0ubuntu3.18_amd64.deb /tmp/debs/
ADD --checksum=sha256:d3df9109d1e8e4ca05630f3a6fb7d2231f71d97fc4205d0681e1c421cc77ce41 \
    ${UBUNTU_SNAPSHOT}/pool/main/p/pinentry/pinentry-curses_1.2.1-3ubuntu5_amd64.deb /tmp/debs/
ADD --checksum=sha256:879bfd7f8a9bc4c0f7cdc777cdd8bc6de5f8c4a2ac80c060322a1b22f13504bb \
    ${UBUNTU_SNAPSHOT}/pool/main/r/readline/readline-common_8.2-4build1_all.deb /tmp/debs/
# Only this installation needs openssl.
RUN dpkg -i /tmp/debs/*.deb && rm -rf /tmp/debs /usr/bin/openssl

# TLS settings for apt, which looks up new pins.
RUN mkdir -p /etc/gnutls \
    && printf '%s\n' '[overrides]' 'tls-disabled-kx = dhe-rsa' >> /etc/gnutls/config \
    && printf 'tls-disabled-group = group-%s\n' ffdhe2048 ffdhe3072 ffdhe4096 ffdhe6144 ffdhe8192 >> /etc/gnutls/config \
    && printf 'insecure-sig = dsa-sha%s\n' 1 224 256 384 512 3-224 3-256 3-384 3-512 >> /etc/gnutls/config

ADD --checksum=sha256:${LIBKMSP11_SHA256} \
    https://github.com/GoogleCloudPlatform/kms-integrations/releases/download/pkcs11-v${LIBKMSP11_VERSION}/libkmsp11-${LIBKMSP11_VERSION}-linux-amd64.tar.gz \
    /tmp/libkmsp11.tar.gz
RUN tar -xzf /tmp/libkmsp11.tar.gz -C /tmp \
    && install -m 644 /tmp/libkmsp11-${LIBKMSP11_VERSION}-linux-amd64/libkmsp11.so /usr/local/lib/ \
    && rm -rf /tmp/libkmsp11*

# The key ring arrives at runtime through KMS_PKCS11_CONFIG.
ENV GNUPGHOME=/root/.gnupg
RUN mkdir -p $GNUPGHOME && chmod 700 $GNUPGHOME \
    && printf '%s\n' \
         'providers kms' \
         'provider-kms-library /usr/local/lib/libkmsp11.so' \
       > $GNUPGHOME/gnupg-pkcs11-scd.conf \
    && printf '%s\n' \
         "scdaemon-program $(which gnupg-pkcs11-scd)" \
       > $GNUPGHOME/gpg-agent.conf

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
ENTRYPOINT ["/entrypoint.sh"]

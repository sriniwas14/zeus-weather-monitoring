FROM eclipse-mosquitto:2.0

COPY config/mosquitto.conf /mosquitto/config/mosquitto.conf
RUN chown mosquitto:mosquitto /mosquitto/config/mosquitto.conf \
    && chmod 0644 /mosquitto/config/mosquitto.conf \
    && mv /usr/sbin/mosquitto /usr/local/bin/mosquitto

EXPOSE 1883 9001

HEALTHCHECK --interval=5s --timeout=3s --retries=5 CMD mosquitto_pub -h 127.0.0.1 -p 1883 -t 'healthcheck' -n >/dev/null 2>&1 || exit 1

CMD ["/usr/local/bin/mosquitto", "-c", "/mosquitto/config/mosquitto.conf"]

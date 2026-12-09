FROM eclipse-mosquitto:2

COPY config/mosquitto.conf /mosquitto/config/mosquitto.conf
RUN chown mosquitto:mosquitto /mosquitto/config/mosquitto.conf \
    && chmod 0644 /mosquitto/config/mosquitto.conf \
    && cp /usr/sbin/mosquitto /usr/local/bin/mosquitto

CMD ["/usr/local/bin/mosquitto", "-c", "/mosquitto/config/mosquitto.conf"]

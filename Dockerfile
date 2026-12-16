FROM scratch
COPY --chmod=755 ocboserver1 /ocboserver1
COPY .env /.env
EXPOSE 4000
ENTRYPOINT ["/ocboserver1"]


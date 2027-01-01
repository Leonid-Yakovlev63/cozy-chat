FROM scratch

COPY chat /app/chat

EXPOSE 8080

ENTRYPOINT ["/app/chat"]

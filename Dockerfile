FROM golang:bookworm
WORKDIR /dspm
COPY ./ ./
RUN make
RUN useradd dspmuser
RUN apt-get update -y 
RUN apt-get install build-essential -y
RUN make
RUN chown -R dspmuser:dspmuser /dspm
RUN chmod +x bin/dspmspawner
USER dspmuser
ENV DSPMSPAWNER_PORT=3000
CMD ["/dspm/bin/dspmspawner", "start_router"]

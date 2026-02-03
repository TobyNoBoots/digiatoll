FROM golang

RUN mkdir /app

ADD . /api

WORKDIR /api

EXPOSE 8081

CMD ["go", "run", "."]
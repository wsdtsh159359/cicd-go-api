FROM 172.17.54.12:1180/devops/golang:1.20-alpine
RUN mkdir -p /app
WORKDIR /app
ADD ./cicd-go-api /app/
RUN cd /app \
  && chmod a+xr -R /app
ENV PATH /app:$PATH
ENV GIN_MODE release
CMD ["cicd-go-api"]

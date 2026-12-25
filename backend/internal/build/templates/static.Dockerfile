FROM nginx:alpine

COPY . /usr/share/nginx/html
RUN rm -f /usr/share/nginx/html/.codedock.Dockerfile

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]

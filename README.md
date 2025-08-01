
Part 1: (Ability to read and compile Golang programs)

**Steps to run:**
1. Change '127.0.0.1' in the code to '0.0.0.0' in main.go in order for the service to be accessible from the external network, then build the Docker image (run inside the root of the repo):
```
docker build -t go-hello-world .
```
2. Run the container, mapping port 8080 and passing the environment variable:
```
docker run -p 8080:8080 -e LISTEN_PORT=8080 go-hello-world
```
3. Open a browser and visit `http://localhost:8080` to see the message.
![](images/browser.png)

**Outputs, assumptions, and explanations:**
1. For easier configuration in the following steps, I chose Alpine; however, to achieve minimal size it can be changed to scratch.

Part 2: (Understanding of containerisation)

**Steps to run:**
1. Create two VMs using multipass, install Docker, and ship the go-hello-world image to vm-b:
```
multipass launch --name vm-a --cpus 2 --memory 2G --disk 10G
multipass launch --name vm-b --cpus 2 --memory 2G --disk 10G
```
Repeat the following steps for vm-a and vm-b (replace vm-x with either vm-a or vm-b):
```
multipass shell vm-x
ubuntu@vm-x:~$ sudo apt-get update
ubuntu@vm-x:~$ curl -fsSL https://get.docker.com | sudo sh
ubuntu@vm-x:~$ sudo usermod -aG docker $USER
```
After running usermod, exit the shell to apply the group changes.

2. Start go-hello-world on vm-b and ensure that the container will restart if it fails for some reason:
```
docker save -o go-hello-world.tar go-hello-world
multipass transfer go-hello-world.tar vm-b:/home/ubuntu/
```
Login to vm-b, then:
```
ubuntu@vm-b:~$ docker load -i /home/ubuntu/go-hello-world.tar

ubuntu@vm-b:~$ docker run -d --name app -p 8080:8080 -e LISTEN_PORT=8080 --restart unless-stopped go-hello-world
c5c90fa6323c4305cf779bfc4ddf2fd0fcc8ba12b6f1abea46d11bf99cd948f3

ubuntu@vm-b:~$ docker ps
CONTAINER ID   IMAGE            COMMAND     CREATED         STATUS         PORTS                                         NAMES
c5c90fa6323c   go-hello-world   "/server"   4 seconds ago   Up 3 seconds   0.0.0.0:8080->8080/tcp, [::]:8080->8080/tcp   app
```

3. Check IP address of vm-b; then curl from vm-a:
```
ubuntu@vm-b:~$ ip addr
```
This retrieves vm-b's IP address (e.g., 192.168.64.3). Then login to vm-a and run the curl command:
```
ubuntu@vm-a:~$ curl -v http://192.168.64.3:8080
*   Trying 192.168.64.3:8080...
* Connected to 192.168.64.3 (192.168.64.3) port 8080
> GET / HTTP/1.1
> Host: 192.168.64.3:8080
> User-Agent: curl/8.5.0
> Accept: */*
> 
< HTTP/1.1 200 OK
< Date: Fri, 01 Aug 2025 00:34:26 GMT
< Content-Length: 14
< Content-Type: text/plain; charset=utf-8
< 
Hello, World!
* Connection #0 to host 192.168.64.3 left intact
```

4. Share the output of the container logs when the application is hit using curl:

Add a few lines in main.go to get more logs:
```
    ......
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        now := time.Now().Format("2006-01-02 15:04:05")
        sourceIP := r.RemoteAddr

        if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
            sourceIP = fwd
        }

        log.Printf("Received hit at %s from %s", now, sourceIP)
        fmt.Fprintln(w, "Hello, World!")
    })
    ......
```

Login to vm-b to check logs:
```
ubuntu@vm-b:~$ docker logs c5c90fa6323c
2025/08/01 00:33:54 Server listening on http://0.0.0.0:8080
2025/08/01 00:34:26 Received hit at 2025-08-01 00:34:26 from 192.168.64.2:54928
```

Part 3: (Basic understanding of Proxies)

Nginx is selected as the proxy solution. Nginx configuration is managed by mounting a local configuration file as a Docker volume into the container.
1. Create the config file for nginx under ./nginx-conf locally:
```
text
server {
    listen 80;
    server_name _;

    location / {
        proxy_pass http://192.168.64.3:8080/;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```
Transfer this file to vm-a:
```
multipass transfer ./nginx-conf/default.conf vm-a:/home/ubuntu/default.conf
multipass shell vm-a
mkdir -p ./nginx-conf
mv ~/default.conf ./nginx-conf/
```

3. Run the nginx container in vm-a:
```
docker pull nginx:latest
docker run -d \
  --name nginx-proxy \
  -v /home/ubuntu/nginx-conf/default.conf:/etc/nginx/conf.d/default.conf:ro \
  -p 80:80 \
  --restart unless-stopped \
  nginx:latest
```

4. Curl from local machine to vm-a:
```
ymw@Adams-Laptop ~ % curl -v http://192.168.64.2:80
*   Trying 192.168.64.2:80...
* Connected to 192.168.64.2 (192.168.64.2) port 80
> GET / HTTP/1.1
> Host: 192.168.64.2
> User-Agent: curl/8.4.0
> Accept: */*
> 
< HTTP/1.1 200 OK
< Server: nginx/1.29.0
< Date: Fri, 01 Aug 2025 00:52:32 GMT
< Content-Type: text/plain; charset=utf-8
< Content-Length: 14
< Connection: keep-alive
< 
Hello, World!
* Connection #0 to host 192.168.64.2 left intact
```
Get output of the container running on vm-b at the same time:
```
ymw@Adams-Laptop ~ % multipass shell vm-b          
Last login: Fri Aug  1 10:38:37 2025 from 192.168.64.1
ubuntu@vm-b:~$ docker logs c5c90fa6323c
2025/08/01 00:33:54 Server listening on http://0.0.0.0:8080
2025/08/01 00:34:26 Received hit at 2025-08-01 00:34:26 from 192.168.64.2:54928
2025/08/01 00:52:32 Received hit at 2025-08-01 00:52:32 from 192.168.64.1
```

Part 4: (Basic understanding of TLS)
1. Generate TLS Certificates locally, modify nginx config and run the updated nginx container:
```
mkdir -p ./nginx-tls
openssl req -x509 -nodes -days 365 \
    -newkey rsa:2048 \
    -keyout ./nginx-tls/nginx-selfsigned.key \
    -out ./nginx-tls/nginx-selfsigned.crt \
    -subj "/C=AU/ST=VIC/L=Melbourne/O=Test/OU=Dev/CN=vm-a-proxy"
```
Update nginx config as below:
```
text
server {
    listen 443 ssl;
    server_name _;

    ssl_certificate /etc/nginx/tls/nginx-selfsigned.crt;
    ssl_certificate_key /etc/nginx/tls/nginx-selfsigned.key;

    location / {
        proxy_pass http://192.168.64.3:8080/;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```
Transfer files to vm-a and run the TLS-enabled nginx proxy container:
```
multipass transfer ./nginx-proxy-conf/default.conf vm-a:/home/ubuntu/nginx-conf/default.conf
multipass transfer ./nginx-tls/nginx-selfsigned.crt vm-a:/home/ubuntu/nginx-selfsigned.crt
multipass transfer ./nginx-tls/nginx-selfsigned.key vm-a:/home/ubuntu/nginx-selfsigned.key
mkdir -p ./nginx-tls
mv ~/default.conf ./nginx-conf/
mv ./nginx-selfsigned.crt ./nginx-tls/
mv ./nginx-selfsigned.key ./nginx-tls/

#stop existing containers first before running the next command
docker run -d \
  --name nginx-tls-proxy \
  -v /home/ubuntu/nginx-conf/default.conf:/etc/nginx/conf.d/default.conf:ro \
  -v /home/ubuntu/nginx-tls:/etc/nginx/tls:ro \
  -p 443:443 \
  --restart unless-stopped \
  nginx:latest
```
2. Test from the local machine and get outputs:
```
ymw@Adams-Laptop ~ % curl -vk https://192.168.64.2/
*   Trying 192.168.64.2:443...
* Connected to 192.168.64.2 (192.168.64.2) port 443
* ALPN: curl offers h2,http/1.1
* (304) (OUT), TLS handshake, Client hello (1):
* (304) (IN), TLS handshake, Server hello (2):
* (304) (IN), TLS handshake, Unknown (8):
* (304) (IN), TLS handshake, Certificate (11):
* (304) (IN), TLS handshake, CERT verify (15):
* (304) (IN), TLS handshake, Finished (20):
* (304) (OUT), TLS handshake, Finished (20):
* SSL connection using TLSv1.3 / AEAD-CHACHA20-POLY1305-SHA256
* ALPN: server accepted http/1.1
* Server certificate:
*  subject: C=AU; ST=VIC; L=Melbourne; O=Test; OU=Dev; CN=vm-a-proxy
*  start date: Aug  1 00:58:38 2025 GMT
*  expire date: Aug  1 00:58:38 2026 GMT
*  issuer: C=AU; ST=VIC; L=Melbourne; O=Test; OU=Dev; CN=vm-a-proxy
*  SSL certificate verify result: self signed certificate (18), continuing anyway.
* using HTTP/1.1
> GET / HTTP/1.1
> Host: 192.168.64.2
> User-Agent: curl/8.4.0
> Accept: */*
> 
< HTTP/1.1 200 OK
< Server: nginx/1.29.0
< Date: Fri, 01 Aug 2025 01:02:19 GMT
< Content-Type: text/plain; charset=utf-8
< Content-Length: 14
< Connection: keep-alive
< 
Hello, World!
* Connection #0 to host 192.168.64.2 left intact

ubuntu@vm-b:~$ docker logs c5c90fa6323c
2025/08/01 00:33:54 Server listening on http://0.0.0.0:8080
2025/08/01 00:34:26 Received hit at 2025-08-01 00:34:26 from 192.168.64.2:54928
2025/08/01 00:52:32 Received hit at 2025-08-01 00:52:32 from 192.168.64.1
2025/08/01 01:02:19 Received hit at 2025-08-01 01:02:19 from 192.168.64.1
```
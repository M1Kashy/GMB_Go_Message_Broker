# Message broker on Go (GMB)

Http broker based on GO

## About

- **__Architecture__** - __MVC__

- **Broker** - Folder with broker

- **Test** - ...

## Start guide

1. Clone repository
```bash
git clone github.com/M1Kashy/GMB_Go_Message_Broker
```
2. Certificates & keys

    **__Before start broker you need to get or generate sertificate and key__**

    if you do not get it - generate!
        1. install mkcert
            ```bash
            sudo apt install mkcert libnss3-tools
            ```
        2. Make local sertificate
            ```
            mkcert -install
            ```
        3. Go to broker/Servers/http1And2
        4. Generate files 
        
            ```bash
            mkcert -cert-file cert.pem -key-file key.pem localhost 127.0.0.1 ::1
            ```

3. Start broker

    **__Using flags:__**
        - port - server port
        - queue_count - count of queues
        - logging - Off/on logs
        - test - test version (__look test directory__)
        - certFile - path to certificate (__leave this blank if you are using generated certificates__)
        - keyFile - path to key (__leave this blank if you are using generated certificates__)

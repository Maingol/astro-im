 #!/bin/sh

 ps -ef|grep astroim-linux-amd64 |awk '{print $2}' |xargs kill -9

 nohup ./bin/astroim-linux-amd64 --conf ./conf.toml > nohup.out 2>&1 &
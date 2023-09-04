 #!/bin/sh

 ps -ef|grep astroim-linux-amd64 |awk '{print $2}' |xargs kill -9
生成pb文件的命令：protoc --go_out=plugins=grpc:../pb push.ext.proto

执行命令的位置：当前proto目录

参数说明：../pb表示生成pb文件的存放位置，push.ext.proto表示使用的proto文件

注意事项：在goland中修改完proto文件之后要control+s保存；不要使用goland的终端执行命令
FROM ubuntu:24.04

RUN wget https://go.dev/dl/go1.25.5.linux-amd64.tar.gz && rm -rf /usr/local/go && tar -C /usr/local -xzf go1.25.5.linux-amd64.tar.gz
RUN export PATH=$PATH:/usr/local/go/bin


RUN git clone 

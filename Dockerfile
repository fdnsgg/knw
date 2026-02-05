FROM google/cloud-sdk:359.0.0

RUN apt-get update && apt-get install -y jq wget
RUN wget https://github.com/mikefarah/yq/releases/download/v4.3.1/yq_linux_amd64 -O /usr/bin/yq &&\
    chmod +x /usr/bin/yq

COPY bin/knw /usr/bin/knw

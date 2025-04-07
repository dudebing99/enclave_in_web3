#!/bin/bash

echo "install docker ..."
dnf install docker -y
usermod -aG docker root

echo "install enclave-cli ..."
dnf install aws-nitro-enclaves-cli -y
dnf install aws-nitro-enclaves-cli-devel -y
usermod -aG ne root
nitro-cli --version

echo "enable auto-start ..."
systemctl enable --now docker
systemctl enable --now nitro-enclaves-allocator.service

echo "start service ..."
systemctl start docker
systemctl start nitro-enclaves-allocator.service

echo "set limits on hardware resources available to enclaves"
sed -i 's/512/4000/g' /etc/nitro_enclaves/allocator.yaml

echo "restart service ..."
systemctl restart nitro-enclaves-allocator.service

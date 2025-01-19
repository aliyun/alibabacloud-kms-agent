# Use the centos image as the base
FROM centos:centos7

# Set the working directory inside the container
WORKDIR /

# Set the entry point to run the kms agent
ENTRYPOINT ["sleep", "360000"]

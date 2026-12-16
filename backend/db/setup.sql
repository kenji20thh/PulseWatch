-- Run once as the postgres superuser.
CREATE USER pulsewatch WITH PASSWORD 'pulsewatch';
CREATE DATABASE pulsewatch OWNER pulsewatch;

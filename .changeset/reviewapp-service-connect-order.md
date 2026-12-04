---
"@gbh-tech/ops": patch
---

`ops reviewapp` creates every service of a new review app before it starts any task, and starts each one with a new deployment. A Service Connect task only resolves the services that existed when it was placed, so a router that started before its coprocessor or subgraphs could not reach them and returned 500 on every request. A task only gets the Service Connect endpoints that existed when its deployment was created, so starting a service needs a new deployment, not only a higher desired count.

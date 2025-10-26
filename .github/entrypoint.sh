#!/bin/bash
aws s3 cp s3://tlenvdafafadsdfafa/partner-crm.env /app/.env
chmod +x /app/main
/app/main

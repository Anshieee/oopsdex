---
title: An AWS access key is in the code
files: '*'
match: '\b(?:AKIA|ASIA)[0-9A-Z]{16}\b'
except: 'EXAMPLE|X-Amz-Credential=|AWSAccessKeyId='
unsafe:
  - 'const s3 = new S3Client({ credentials: { accessKeyId: "AKIA0123456789ABCDEF" } });'
  - 'AWS_ACCESS_KEY_ID=ASIA0123456789ABCDEF'
safe:
  - 'aws_access_key_id = AKIAIOSFODNN7EXAMPLE'
  - 'https://files.s3.amazonaws.com/a.pdf?X-Amz-Credential=AKIA0123456789ABCDEF%2F20260101'
  - 'const s3 = new S3Client({ region: "eu-central-1" });'
links:
  - https://docs.aws.amazon.com/IAM/latest/UserGuide/id-credentials-access-keys-update.html
  - https://docs.aws.amazon.com/sdkref/latest/guide/access.html
---

## Risk
Programs search public code for these keys all day, and find them within minutes. With
one, an attacker can read your files, delete them, or start servers that you pay for.

## Fix
1. Make a new key in the AWS console under IAM, and deactivate the old one. Deleting it
   from the code isn't enough: Git still has it, and somebody may have copied it.
2. Look at the last days in CloudTrail and in your bill for things you didn't do.
3. Keep the new key out of the code. The AWS tools find it by themselves in the settings
   `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`.
4. On a server at AWS, use a role instead. Then there is no key at all.

# Security policy

## Reporting a vulnerability

Please report security issues **privately** using GitHub's private vulnerability reporting:
open the repository's **Security** tab and choose **Report a vulnerability**. Do not open a
public issue or pull request for something exploitable.

## What is in scope

- The GitHub Actions workflows, particularly the publish workflow that pushes the `catalog`
  branch.
- The builder (`backend/cmd/build-snapshot`): ways to get data published that CI did not
  validate, or to change a published file in place.
- Data integrity: ways to get tampered content published, or to corrupt or remove published
  data.

The hosted API was retired in December 2026 and is out of scope. Also out of scope: findings
that need a compromised maintainer account, and GitHub itself (report those to GitHub).

## What to expect

This is a solo-maintainer background project. I will aim to acknowledge a report within a
week and to keep you updated, but I cannot promise fix timelines. Please give me a reasonable
chance to fix an issue before disclosing it publicly. Good-faith research is welcome.

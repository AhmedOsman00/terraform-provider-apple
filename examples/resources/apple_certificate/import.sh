# By serial number, Apple's ID, or a display name only one certificate carries.
terraform import apple_certificate.distribution 6B8F1C0A3E2D4F59
terraform import apple_certificate.distribution A45P3K3D2H

# Apple returns no CSR, so csr_content imports as null. Set it to a CSR made
# from the private key the certificate was issued for, and the next plan records
# it in place. A CSR from any other key replaces the certificate, which revokes
# the original.

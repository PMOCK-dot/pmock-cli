class PmockCli < Formula
  desc "PMOCK open API command line client"
  homepage "https://github.com/PMOCK-dot/pmock-cli"
  version "0.4.2"
  license "Apache-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_arm64.tar.gz"
      sha256 "e29f484f9fa83c9cad1638fcb86d8088c3c0bc9ffa23858e50ccc9b2100e571a"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_amd64.tar.gz"
      sha256 "fc92edb663d9ddfd52b8cd620077b47ee05d1d7ee197bce3514b4d1be2d26770"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_arm64.tar.gz"
      sha256 "392f1af536e64377dd8625023f91f9318bf0347ef3c878efcd58826322051747"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_amd64.tar.gz"
      sha256 "7e3e772c17a3449cdde912258a9cff5de1c8f5b77eb2f0c7af7c8184bf619469"
    end
  end

  def install
    bin.install "pmock-cli"
  end

  test do
    assert_match "0.4.2", shell_output("#{bin}/pmock-cli --version")
  end
end

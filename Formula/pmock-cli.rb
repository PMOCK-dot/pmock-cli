class PmockCli < Formula
  desc "PMOCK open API command line client"
  homepage "https://github.com/PMOCK-dot/pmock-cli"
  version "0.2.0"
  license "Apache-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_arm64.tar.gz"
      sha256 "1d8226d9805a5fefb0e7a5b7cf30ba6faffaca0f27a8d44bcd3a533356a0e47b"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_amd64.tar.gz"
      sha256 "a8845f08a252a10fe89051cfb7a75142a1fe94abe94e2c69b02b67c3dc6a1421"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_arm64.tar.gz"
      sha256 "94a4b17dc9602365a830b55f403c5a5bb7eee1739794fa4cde4df38a92e6b778"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_amd64.tar.gz"
      sha256 "58daee7f5b4a367be8748d84eb5e7a87ef591ec7b51821eb3006e97b5ad10b10"
    end
  end

  def install
    bin.install "pmock-cli"
  end

  test do
    assert_match "0.2.0", shell_output("#{bin}/pmock-cli --version")
  end
end

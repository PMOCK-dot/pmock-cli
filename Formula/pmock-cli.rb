class PmockCli < Formula
  desc "PMOCK open API command line client"
  homepage "https://github.com/PMOCK-dot/pmock-cli"
  version "0.5.0"
  license "Apache-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_arm64.tar.gz"
      sha256 "c7986a3d9940bf22eafc48d70dc1a038778ced6af5a9ddce7e409744b698d8bf"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_amd64.tar.gz"
      sha256 "62181559be138ea305ac13f8ebc8aafbeb1668887f5970583ca1b5c2c3edb324"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_arm64.tar.gz"
      sha256 "a816d51d3e3a9205f2fb5e120e91136e7a5d858980b25c37c20a1ab5492da490"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_amd64.tar.gz"
      sha256 "064f7f5ae5dd57a5437a1b5a5cb866fa87f84e9db6daa626213c5a83f8699bb5"
    end
  end

  def install
    bin.install "pmock-cli"
  end

  test do
    assert_match "0.5.0", shell_output("#{bin}/pmock-cli --version")
  end
end

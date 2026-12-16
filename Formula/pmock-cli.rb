class PmockCli < Formula
  desc "PMOCK open API command line client"
  homepage "https://github.com/PMOCK-dot/pmock-cli"
  version "0.2.1"
  license "Apache-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_arm64.tar.gz"
      sha256 "b53178e1c44bc6be1c6f6a99e901a5b1afd5f516b54eedb128c20bc299b6786d"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_amd64.tar.gz"
      sha256 "70efb949203c78df97d0deb64ade90aa472c2b6af62db40068d6f6a9ebbe86af"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_arm64.tar.gz"
      sha256 "0836c112e47ea0a9b6bc168d2581839b86868dda0db625b5964a0450cea67ae1"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_amd64.tar.gz"
      sha256 "d58be661fa638a0b7ba5cb999dcd9393a33d0e4c2438bb1b52e0cef27aa69efa"
    end
  end

  def install
    bin.install "pmock-cli"
  end

  test do
    assert_match "0.2.1", shell_output("#{bin}/pmock-cli --version")
  end
end

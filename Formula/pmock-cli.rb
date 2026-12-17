class PmockCli < Formula
  desc "PMOCK open API command line client"
  homepage "https://github.com/PMOCK-dot/pmock-cli"
  version "0.3.0"
  license "Apache-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_arm64.tar.gz"
      sha256 "427c00242afb0b9e975e6797606692761dce7ab9575f7f8b2d0c55b909b56836"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_amd64.tar.gz"
      sha256 "88fe9a5f1cfc35524092a15386a8e0cea99c06c13234cca1dffd90709728ca22"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_arm64.tar.gz"
      sha256 "284a5f7fcb4e2d157d3879ee19ce6b4c650085c0e9255550ec028719879fe5c9"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_amd64.tar.gz"
      sha256 "78610ee927a041ef78c5572b1cdd8f0e8afadca13e5cab5add59648954cd6cdf"
    end
  end

  def install
    bin.install "pmock-cli"
  end

  test do
    assert_match "0.3.0", shell_output("#{bin}/pmock-cli --version")
  end
end

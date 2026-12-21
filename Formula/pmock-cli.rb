class PmockCli < Formula
  desc "PMOCK open API command line client"
  homepage "https://github.com/PMOCK-dot/pmock-cli"
  version "0.4.0"
  license "Apache-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_arm64.tar.gz"
      sha256 "9c9089e7cc5da992c23b40a0968ddd4c157a6b6ca2193e2d68846f18f27f0acb"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_amd64.tar.gz"
      sha256 "ae43e04aeeee81d2a996161416b6ce3e666e7617328ccb9826217e18af8452f5"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_arm64.tar.gz"
      sha256 "7e915215bc3ef1169fde714fe4bed3ab0d63cf13259d1a8ea0bf8a570e37d400"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_amd64.tar.gz"
      sha256 "012fce8a1ea9948c46367050d7bd726c99e4edbf4d93ba94f89e65a351cba414"
    end
  end

  def install
    bin.install "pmock-cli"
  end

  test do
    assert_match "0.4.0", shell_output("#{bin}/pmock-cli --version")
  end
end

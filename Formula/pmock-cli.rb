class PmockCli < Formula
  desc "PMOCK open API command line client"
  homepage "https://github.com/PMOCK-dot/pmock-cli"
  version "0.3.1"
  license "Apache-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_arm64.tar.gz"
      sha256 "ca84a87fdb8a620bc1fddbf05afc868866dd45c64f10134b89bbe72868edd59d"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_amd64.tar.gz"
      sha256 "7a5e3231ad213dfdc0c893bda2e2772f8a7192f14fc6952958693be241c54091"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_arm64.tar.gz"
      sha256 "cef47b38694bfc2d473272d4875bd592a014f45b12742f49593bfd2f1aca562d"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_amd64.tar.gz"
      sha256 "dd8b66f5c8b924416fc7be2e5602f58bfbce2f4821edffa3ae2050a5c3f6ed84"
    end
  end

  def install
    bin.install "pmock-cli"
  end

  test do
    assert_match "0.3.1", shell_output("#{bin}/pmock-cli --version")
  end
end

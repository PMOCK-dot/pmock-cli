class PmockCli < Formula
  desc "PMOCK open API command line client"
  homepage "https://github.com/PMOCK-dot/pmock-cli"
  version "0.4.3"
  license "Apache-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_arm64.tar.gz"
      sha256 "0beacbea85161be410a6e0d5016c1900548047322306565c3c9cde127adaef75"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_darwin_amd64.tar.gz"
      sha256 "f17b2ab819b937e10020022db393a3578a6e8245e78326888e2bbbc1b211b69d"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_arm64.tar.gz"
      sha256 "b95468b9e467238d2f548af8eb514faa82520813b169bb6c2e5245c9205eae27"
    else
      url "https://github.com/PMOCK-dot/pmock-cli/releases/download/v#{version}/pmock-cli_#{version}_linux_amd64.tar.gz"
      sha256 "68304640d492e4927eacae2290a9da3840d8616c89942ecbf7535b5f9e788a75"
    end
  end

  def install
    bin.install "pmock-cli"
  end

  test do
    assert_match "0.4.3", shell_output("#{bin}/pmock-cli --version")
  end
end

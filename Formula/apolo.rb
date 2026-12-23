class Apolo < Formula
  desc "Music downloader for your terminal that needs no manual"
  homepage "https://github.com/ikerbrandao/Apolo"
  version "1.4.6"
  license "MIT"

  depends_on "ffmpeg"

  on_macos do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.4.6/apolo-darwin-arm64.tar.gz"
      sha256 "6cd88dab13e49257aa747f6752f1464c793208c6f83a767f3a6123591062d1c9"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.4.6/apolo-darwin-amd64.tar.gz"
      sha256 "c6b4ab9d435d8493e88a109f43df61c80498c0c1f3a4e468f86dac9b776d5e35"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.4.6/apolo-linux-arm64.tar.gz"
      sha256 "7fee1c460ee1b56d3d09efccc3179597cc9da62878baf181dffa616e7e5d19e3"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.4.6/apolo-linux-amd64.tar.gz"
      sha256 "fe6d195f0f733617b5b4e93540a659b6d50717c1604af90cd433ec89db263faa"
    end
  end

  def install
    libexec.install "apolo"
    # Homebrew does the updates, so Apolo must not replace itself.
    (bin/"apolo").write_env_script libexec/"apolo", APOLO_NO_UPDATE: "1"
  end

  test do
    assert_equal "Apolo v#{version}", shell_output("#{bin}/apolo --version").strip
  end
end

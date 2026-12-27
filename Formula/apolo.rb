class Apolo < Formula
  desc "Music downloader for your terminal that needs no manual"
  homepage "https://github.com/ikerbrandao/Apolo"
  version "1.6.2"
  license "MIT"

  depends_on "ffmpeg"

  on_macos do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.2/apolo-darwin-arm64.tar.gz"
      sha256 "f17e4881d890adfa174d99318e49e83e9ca071624065774f309857d0b91cf964"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.2/apolo-darwin-amd64.tar.gz"
      sha256 "57687254e8d958634c4fb07f2482a58bb1ae685f5690b26190f7ee860bffc3e7"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.2/apolo-linux-arm64.tar.gz"
      sha256 "b1f3d44a535738a1db30c71798289495002f9c3fa2cd2a73940a5726a6bf3c3b"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.6.2/apolo-linux-amd64.tar.gz"
      sha256 "18fa552e7a828f09b4b341e67e9e94f69a4bbf4490c3c9664aea75c6a0a11a17"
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

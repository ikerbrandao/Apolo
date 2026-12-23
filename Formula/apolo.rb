class Apolo < Formula
  desc "Music downloader for your terminal that needs no manual"
  homepage "https://github.com/ikerbrandao/Apolo"
  version "1.5.0"
  license "MIT"

  depends_on "ffmpeg"

  on_macos do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.5.0/apolo-darwin-arm64.tar.gz"
      sha256 "b24abb139c2197364db304ead12bcd930fe194702954dcb1ac5249b2f5be1953"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.5.0/apolo-darwin-amd64.tar.gz"
      sha256 "2e45a57d33bc5e7ed41376c50f4d6bc9e105552db61eb6a793cc763ab09c6a0c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.5.0/apolo-linux-arm64.tar.gz"
      sha256 "4d7e9e79ed411d209a7d45cf87f121b5de8517ae799ced244846e124a908745d"
    end
    on_intel do
      url "https://github.com/ikerbrandao/Apolo/releases/download/v1.5.0/apolo-linux-amd64.tar.gz"
      sha256 "60c93763fbee0b5437902d7080cd234084f9814d2ce593188699fe476b11a5e5"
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

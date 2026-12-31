class David < Formula
  desc "Music downloader for your terminal that needs no manual"
  homepage "https://github.com/ikerbrandao/David"
  version "1.6.2"
  license "MIT"

  depends_on "ffmpeg"

  on_macos do
    on_arm do
      url "https://github.com/ikerbrandao/David/releases/download/v1.6.2/david-darwin-arm64.tar.gz"
      sha256 "f17e4881d890adfa174d99318e49e83e9ca071624065774f309857d0b91cf964"
    end
    on_intel do
      url "https://github.com/ikerbrandao/David/releases/download/v1.6.2/david-darwin-amd64.tar.gz"
      sha256 "57687254e8d958634c4fb07f2482a58bb1ae685f5690b26190f7ee860bffc3e7"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ikerbrandao/David/releases/download/v1.6.2/david-linux-arm64.tar.gz"
      sha256 "b1f3d44a535738a1db30c71798289495002f9c3fa2cd2a73940a5726a6bf3c3b"
    end
    on_intel do
      url "https://github.com/ikerbrandao/David/releases/download/v1.6.2/david-linux-amd64.tar.gz"
      sha256 "18fa552e7a828f09b4b341e67e9e94f69a4bbf4490c3c9664aea75c6a0a11a17"
    end
  end

  def install
    libexec.install "david"
    # Homebrew does the updates, so David must not replace itself.
    (bin/"david").write_env_script libexec/"david", DAVID_NO_UPDATE: "1"
    # Linux does not know that DAVID and David are the same. The last name is
    # the one it had up to version 1.6.
    letters = "david".chars.map { |c| [c, c.upcase] }
    names = letters[0].product(*letters[1..]).map(&:join)
    (names + ["apolo"]).each do |name|
      bin.install_symlink bin/"david" => name unless (bin/name).exist?
    end
  end

  test do
    %w[david David DAVID dAvId apolo].each do |name|
      assert_equal "David v#{version}", shell_output("#{bin}/#{name} --version").strip
    end
  end
end

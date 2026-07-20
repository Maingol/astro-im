package signal

import "testing"

func TestFlow(t *testing.T) {
	msA := NewMemoryStore()
	msB := NewMemoryStore()

	// Alice
	idA := GenerateRegistrationId()
	msA.PutLocalRegistrationID(idA)

	ikpA := GenerateIdentityKeyPair()
	msA.PutIdentityKeyPair(ikpA)

	// 一次性使用的密钥对队列，安装时生成，不足时补
	pkA := GeneratePreKey(1)
	msA.PutPreKey(1, pkA)

	spkA := GenerateSignedPreKey(ikpA, 1)
	msA.PutSignedPreKey(1, spkA)

	// Bob

	idB := GenerateRegistrationId()
	msB.PutLocalRegistrationID(idB)

	ikpB := GenerateIdentityKeyPair()
	msB.PutIdentityKeyPair(ikpB)

	pkB := GeneratePreKey(1)
	msB.PutPreKey(1, pkB)

	spkB := GenerateSignedPreKey(ikpB, 1)
	msB.PutSignedPreKey(1, spkB)

	bobPreKeys := BobPreKeyBundle{
		Recipient:      NewAddress("+141566112222", 1),
		RegistrationId: idB,
		DeviceID:       1,

		IdentityKeyPub: ikpB.Pub,

		SignedPreKeyID:        1,
		SignedPreKeyPub:       spkB.Pub,
		SignedPreKeySignature: spkB.Signature,

		OneTimePreKeyID:  1,
		OneTimePreKeyPub: pkB.Pub,
	}

	// Alice 计算出的消息密钥 ss
	ss, err := NewSenderSession(msA, &bobPreKeys)
	if err != nil {
		t.Fatal(err)
	}

	// Alice 使用消息密钥 ss 对消息进行加密，连同自己的身份公钥 IPK-A 和临时公钥 EPK-A 一同发给 Bob
	aliceMsg, err := ss.sendFirstMessage([]byte("Hello World!!!"))
	if err != nil {
		t.Fatal(err)
	}

	// Bob 收到 Alice 的信息后，取出 Alice 的 2 个公钥，连同自己的密钥，使用与 Alice 相同的算法计算消息密钥 rs
	rs, err := NewReceiverSession(msB, aliceMsg)
	if err != nil {
		t.Fatal(err)
	}

	plaintext, err := rs.processFirstMessage()
	if err != nil {
		t.Fatal(err)
	}

	if plaintext != "Hello World!!!" {
		t.Errorf("Message failed to decrypt")
	}

	t.Logf("Decryption successful: %s", plaintext)

}

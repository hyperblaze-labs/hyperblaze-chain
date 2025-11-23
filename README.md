<p align="center">
  <img width="100%" alt="HyperBlazeVM" src="assets/avalanche3.png>
</p>
<p align="center">
  Place limit orders and trade on the fastest CLOB on chain
</p>


---

The HyperBlaze is a central limit order book hosted on an avalanche subnet and build on top of the hyperSDK.


## Demos

The first step to running these demos is to launch your own `hyperblaze` Subnet. You
can do so by running the following command from this location (may take a few
minutes):
```bash
export CGO_CFLAGS="-O -D__BLST_PORTABLE__"
./scripts/run.sh;
```

_By default, this allocates all funds on the network to
`token1rvzhmceq997zntgvravfagsks6w0ryud3rylh4cdvayry0dl97nsjzf3yp`. The private
key for this address is
`0x323b1d8f4eed5f0da9da93071b034f2dce9d2d22692c172f3cb252a64ddfafd01b057de320297c29ad0c1f589ea216869cf1938d88c9fbd70d6748323dbf2fa7`.
For convenience, this key has is also stored at `demo.pk`._

_If you don't need 2 Subnets for your testing, you can run `MODE="run-single"
./scripts/run.sh`._

To make it easy to interact with the `hyperblaze`, we implemented the `hyper-cli`.
Next, you'll need to build this. You can use the following command from this location
to do so:
```bash
./scripts/build.sh
```

_This command will put the compiled CLI in `./build/hyper-cli`._

Lastly, you'll need to add the chains you created and the default key to the
`hyper-cli`. You can use the following commands from this location to do so:
```bash
./build/hyper-cli key import demo.pk
./build/hyper-cli chain import-anr
```

_`chain import-anr` connects to the Avalanche Network Runner server running in
the background and pulls the URIs of all nodes tracking each chain you
created._

#### Step 1: Create Your Asset
First up, let's create our own asset. You can do so by running the following
command from this location:
```bash
./build/hyper-cli action create-asset
```

When you are done, the output should look something like this:
```./build/hyper-cli action create-asset

database: .hyper-cli
address: token1rvzhmceq997zntgvravfagsks6w0ryud3rylh4cdvayry0dl97nsjzf3yp
chainID: Em2pZtHr7rDCzii43an2bBi1M2mTFyLN33QP1Xfjy7BcWtaH9
metadata (can be changed later): this is the official swissborg token
continue (y/n): y
✅ txID: 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug
```

_`txID` is the `assetID` of your new asset._

The "loaded address" here is the address of the default private key (`demo.pk`). We
use this key to authenticate all interactions with the `tokenvm`.

#### Step 2: Mint Your Asset
After we've created our own asset, we can now mint some of it. You can do so by
running the following command from this location:
```bash
./build/hyper-cli action mint-asset
```

When you are done, the output should look something like this (usually easiest
just to mint to yourself).
```
database: .hyper-cli
address: token1rvzhmceq997zntgvravfagsks6w0ryud3rylh4cdvayry0dl97nsjzf3yp
chainID: Em2pZtHr7rDCzii43an2bBi1M2mTFyLN33QP1Xfjy7BcWtaH9
assetID: 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug
metadata: this is the official swissborg token supply: 0
recipient: token1rvzhmceq997zntgvravfagsks6w0ryud3rylh4cdvayry0dl97nsjzf3yp
amount: 10000
continue (y/n): y
✅ txID: X1E5CVFgFFgniFyWcj5wweGg66TyzjK2bMWWTzFwJcwFYkF72
```

#### Step 3: View Your Balance
Now, let's check that the mint worked right by checking our balance. You can do
so by running the following command from this location:
```bash
./build/hyper-cli key balance
```

When you are done, the output should look something like this:
```
database: .hyper-cli
address: token1rvzhmceq997zntgvravfagsks6w0ryud3rylh4cdvayry0dl97nsjzf3yp
chainID: Em2pZtHr7rDCzii43an2bBi1M2mTFyLN33QP1Xfjy7BcWtaH9
assetID (use HYPE for native token): 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug
metadata: this is the official swissborg token supply: 10000 warp: false
balance: 10000 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug
```
#### Step 4: Create an OrderBook

So, now in our VM we have 2 tokens, one called `HYPE` (native token) and one called 
`BORG` (the newly created one). We can now begin to trade them. To do so we need and OrderBook,
for this demo we will set the BORG token as the base of the book and the HYPE token as the quote. 
This action will create both the buying side of the book and the selling side

```bash
./build/hyper-cli action create-orderbook
```

When you are done, the output should look something like this:
```
database: .hyper-cli
address: token1qrzvk4zlwj9zsacqgtufx7zvapd3quufqpxk5rsdd4633m4wz2fdj73w34s
chainID: tJLj5TXeGTN17YLC9vz3ZTGCxKehG4sNzJNatE9V2mV5FEMS4
baseId: 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug
quoteId: X1E5CVFgFFgniFyWcj5wweGg66TyzjK2bMWWTzFwJcwFYkF72
seatsSize: 10
bookSize: 10
✅ txID: 23pgjcHWSwMRmhVgvCCQb7JTBEUkBrPfhLbQtT6DJDBf3WsHJ8
```

#### Step 5: Create a Seat for your Trader

The Seat will contain le pending balances, the amount of token A that will sit in the bid/ask
and the amount of token B that have been received in exchange for some token A

```bash
./build/hyper-cli action create-seat
```

When you are done, the output should look something like this:
```
./build/hyper-cli action create-seat
database: .hyper-cli
address: token1qrzvk4zlwj9zsacqgtufx7zvapd3quufqpxk5rsdd4633m4wz2fdj73w34s
chainID: 2KBEdueX3Kq3rsshfmfxJxTEzc4s2GFxZC9smENqpGrsw4bjKg
baseId: 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug
quoteId: X1E5CVFgFFgniFyWcj5wweGg66TyzjK2bMWWTzFwJcwFYkF72
continue (y/n): y
✅ txID: 2pgtUF3z3i9NowfESYLjXfHP3VU1Sti1Y3FmmUteddYywYfDS
```

#### Step 6: Create a Limit Order

Now that we have our OrderBook created, we can create our first order. 
You can do so by running the following command from this location:
```bash
./build/hyper-cli action create-limit-order
```

The output should look something like this:

```
database: .hyper-cli
address: token1qrzvk4zlwj9zsacqgtufx7zvapd3quufqpxk5rsdd4633m4wz2fdj73w34s
chainID: tJLj5TXeGTN17YLC9vz3ZTGCxKehG4sNzJNatE9V2mV5FEMS4
baseId: 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug
quoteId: X1E5CVFgFFgniFyWcj5wweGg66TyzjK2bMWWTzFwJcwFYkF72
amount: 1000000
price: 2000000
side (y/n): y
continue (y/n): y
✅ txID: 2vNGtiwJedXtYoAzwTnWcmQQDj9CuGa7yjTHxkmjDK5fV4L5ok
```
Note that the amounts should be scaled by a factor of 1_000_000
_`side` is the `direction` of the new order. If set to true then the order is a buying one, otherwise it is a selling order._

#### Bonus: Watch Activity in Real-Time
To provide a better sense of what is actually happening on-chain, the
`hyper-cli` comes bundled with a simple explorer that logs all blocks/txs that
occur on-chain. You can run this utility by running the following command from
this location:
```bash
./build/hyper-cli chain watch
```

If you run it correctly, you'll see the following input (will run until the
network shuts down or you exit):
```
database: .hyper-cli
available chains: 2 excluded: []
0) chainID: Em2pZtHr7rDCzii43an2bBi1M2mTFyLN33QP1Xfjy7BcWtaH9
1) chainID: cKVefMmNPSKmLoshR15Fzxmx52Y5yUSPqWiJsNFUg1WgNQVMX
select chainID: 0
watching for new blocks on Em2pZtHr7rDCzii43an2bBi1M2mTFyLN33QP1Xfjy7BcWtaH9 👀
height:13 txs:1 units:488 root:2po1n8rqdpNuwpMGndqC2hjt6Xa3cUDsjEpm7D6u9kJRFEPmdL avg TPS:0.026082
✅ 2Qb172jGBtjTTLhrzYD8ZLatjg6FFmbiFSP6CBq2Xy4aBV2WxL actor: token1rvzhmceq997zntgvravfagsks6w0ryud3rylh4cdvayry0dl97nsjzf3yp units: 488 summary (*actions.CreateOrder): [1.000000000 HYPE -> 10 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug (supply: 50 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug)]
height:14 txs:1 units:1536 root:2vqraWhyd98zVk2ALMmbHPApXjjvHpxh4K4u1QhSb6i3w4VZxM avg TPS:0.030317
✅ 2H7wiE5MyM4JfRgoXPVP1GkrrhoSXL25iDPJ1wEiWRXkEL1CWz actor: token1rvzhmceq997zntgvravfagsks6w0ryud3rylh4cdvayry0dl97nsjzf3yp units: 1536 summary (*actions.FillOrder): [2.000000000 HYPE -> 20 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug (remaining: 30 27grFs9vE2YP9kwLM5hQJGLDvqEY9ii71zzdoRHNGC4Appavug)]
height:15 txs:1 units:464 root:u2FyTtup4gwPfEFybMNTgL2svvSnajfGH4QKqiJ9vpZBSvx7q avg TPS:0.036967
✅ Lsad3MZ8i5V5hrGcRxXsghV5G1o1a9XStHY3bYmg7ha7W511e actor: token1rvzhmceq997zntgvravfagsks6w0ryud3rylh4cdvayry0dl97nsjzf3yp units: 464 summary (*actions.CloseOrder): [orderID: 2Qb172jGBtjTTLhrzYD8ZLatjg6FFmbiFSP6CBq2Xy4aBV2WxL]
```
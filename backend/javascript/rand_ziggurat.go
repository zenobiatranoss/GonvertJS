package javascript

// randZigguratRuntimeSource carries the distribution tables and the draws that
// read them. The tables are the Go runtime constants, written as JavaScript
// values; the float ones are rounded to the float32 shape Go gives them.
func randZigguratRuntimeSource() string {
	return `
const go2jsRandKE = [
	0xe290a139 >>> 0, 0x0 >>> 0, 0x9beadebc >>> 0, 0xc377ac71 >>> 0, 0xd4ddb990 >>> 0, 0xde893fb8 >>> 0, 0xe4a8e87c >>> 0, 0xe8dff16a >>> 0,
	0xebf2deab >>> 0, 0xee49a6e8 >>> 0, 0xf0204efd >>> 0, 0xf19bdb8e >>> 0, 0xf2d458bb >>> 0, 0xf3da104b >>> 0, 0xf4b86d78 >>> 0, 0xf577ad8a >>> 0,
	0xf61de83d >>> 0, 0xf6afb784 >>> 0, 0xf730a573 >>> 0, 0xf7a37651 >>> 0, 0xf80a5bb6 >>> 0, 0xf867189d >>> 0, 0xf8bb1b4f >>> 0, 0xf9079062 >>> 0,
	0xf94d70ca >>> 0, 0xf98d8c7d >>> 0, 0xf9c8928a >>> 0, 0xf9ff175b >>> 0, 0xfa319996 >>> 0, 0xfa6085f8 >>> 0, 0xfa8c3a62 >>> 0, 0xfab5084e >>> 0,
	0xfadb36c8 >>> 0, 0xfaff0410 >>> 0, 0xfb20a6ea >>> 0, 0xfb404fb4 >>> 0, 0xfb5e2951 >>> 0, 0xfb7a59e9 >>> 0, 0xfb95038c >>> 0, 0xfbae44ba >>> 0,
	0xfbc638d8 >>> 0, 0xfbdcf892 >>> 0, 0xfbf29a30 >>> 0, 0xfc0731df >>> 0, 0xfc1ad1ed >>> 0, 0xfc2d8b02 >>> 0, 0xfc3f6c4d >>> 0, 0xfc5083ac >>> 0,
	0xfc60ddd1 >>> 0, 0xfc708662 >>> 0, 0xfc7f8810 >>> 0, 0xfc8decb4 >>> 0, 0xfc9bbd62 >>> 0, 0xfca9027c >>> 0, 0xfcb5c3c3 >>> 0, 0xfcc20864 >>> 0,
	0xfccdd70a >>> 0, 0xfcd935e3 >>> 0, 0xfce42ab0 >>> 0, 0xfceebace >>> 0, 0xfcf8eb3b >>> 0, 0xfd02c0a0 >>> 0, 0xfd0c3f59 >>> 0, 0xfd156b7b >>> 0,
	0xfd1e48d6 >>> 0, 0xfd26daff >>> 0, 0xfd2f2552 >>> 0, 0xfd372af7 >>> 0, 0xfd3eeee5 >>> 0, 0xfd4673e7 >>> 0, 0xfd4dbc9e >>> 0, 0xfd54cb85 >>> 0,
	0xfd5ba2f2 >>> 0, 0xfd62451b >>> 0, 0xfd68b415 >>> 0, 0xfd6ef1da >>> 0, 0xfd750047 >>> 0, 0xfd7ae120 >>> 0, 0xfd809612 >>> 0, 0xfd8620b4 >>> 0,
	0xfd8b8285 >>> 0, 0xfd90bcf5 >>> 0, 0xfd95d15e >>> 0, 0xfd9ac10b >>> 0, 0xfd9f8d36 >>> 0, 0xfda43708 >>> 0, 0xfda8bf9e >>> 0, 0xfdad2806 >>> 0,
	0xfdb17141 >>> 0, 0xfdb59c46 >>> 0, 0xfdb9a9fd >>> 0, 0xfdbd9b46 >>> 0, 0xfdc170f6 >>> 0, 0xfdc52bd8 >>> 0, 0xfdc8ccac >>> 0, 0xfdcc542d >>> 0,
	0xfdcfc30b >>> 0, 0xfdd319ef >>> 0, 0xfdd6597a >>> 0, 0xfdd98245 >>> 0, 0xfddc94e5 >>> 0, 0xfddf91e6 >>> 0, 0xfde279ce >>> 0, 0xfde54d1f >>> 0,
	0xfde80c52 >>> 0, 0xfdeab7de >>> 0, 0xfded5034 >>> 0, 0xfdefd5be >>> 0, 0xfdf248e3 >>> 0, 0xfdf4aa06 >>> 0, 0xfdf6f984 >>> 0, 0xfdf937b6 >>> 0,
	0xfdfb64f4 >>> 0, 0xfdfd818d >>> 0, 0xfdff8dd0 >>> 0, 0xfe018a08 >>> 0, 0xfe03767a >>> 0, 0xfe05536c >>> 0, 0xfe07211c >>> 0, 0xfe08dfc9 >>> 0,
	0xfe0a8fab >>> 0, 0xfe0c30fb >>> 0, 0xfe0dc3ec >>> 0, 0xfe0f48b1 >>> 0, 0xfe10bf76 >>> 0, 0xfe122869 >>> 0, 0xfe1383b4 >>> 0, 0xfe14d17c >>> 0,
	0xfe1611e7 >>> 0, 0xfe174516 >>> 0, 0xfe186b2a >>> 0, 0xfe19843e >>> 0, 0xfe1a9070 >>> 0, 0xfe1b8fd6 >>> 0, 0xfe1c8289 >>> 0, 0xfe1d689b >>> 0,
	0xfe1e4220 >>> 0, 0xfe1f0f26 >>> 0, 0xfe1fcfbc >>> 0, 0xfe2083ed >>> 0, 0xfe212bc3 >>> 0, 0xfe21c745 >>> 0, 0xfe225678 >>> 0, 0xfe22d95f >>> 0,
	0xfe234ffb >>> 0, 0xfe23ba4a >>> 0, 0xfe241849 >>> 0, 0xfe2469f2 >>> 0, 0xfe24af3c >>> 0, 0xfe24e81e >>> 0, 0xfe25148b >>> 0, 0xfe253474 >>> 0,
	0xfe2547c7 >>> 0, 0xfe254e70 >>> 0, 0xfe25485a >>> 0, 0xfe25356a >>> 0, 0xfe251586 >>> 0, 0xfe24e88f >>> 0, 0xfe24ae64 >>> 0, 0xfe2466e1 >>> 0,
	0xfe2411df >>> 0, 0xfe23af34 >>> 0, 0xfe233eb4 >>> 0, 0xfe22c02c >>> 0, 0xfe22336b >>> 0, 0xfe219838 >>> 0, 0xfe20ee58 >>> 0, 0xfe20358c >>> 0,
	0xfe1f6d92 >>> 0, 0xfe1e9621 >>> 0, 0xfe1daef0 >>> 0, 0xfe1cb7ac >>> 0, 0xfe1bb002 >>> 0, 0xfe1a9798 >>> 0, 0xfe196e0d >>> 0, 0xfe1832fd >>> 0,
	0xfe16e5fe >>> 0, 0xfe15869d >>> 0, 0xfe141464 >>> 0, 0xfe128ed3 >>> 0, 0xfe10f565 >>> 0, 0xfe0f478c >>> 0, 0xfe0d84b1 >>> 0, 0xfe0bac36 >>> 0,
	0xfe09bd73 >>> 0, 0xfe07b7b5 >>> 0, 0xfe059a40 >>> 0, 0xfe03644c >>> 0, 0xfe011504 >>> 0, 0xfdfeab88 >>> 0, 0xfdfc26e9 >>> 0, 0xfdf98629 >>> 0,
	0xfdf6c83b >>> 0, 0xfdf3ec01 >>> 0, 0xfdf0f04a >>> 0, 0xfdedd3d1 >>> 0, 0xfdea953d >>> 0, 0xfde7331e >>> 0, 0xfde3abe9 >>> 0, 0xfddffdfb >>> 0,
	0xfddc2791 >>> 0, 0xfdd826cd >>> 0, 0xfdd3f9a8 >>> 0, 0xfdcf9dfc >>> 0, 0xfdcb1176 >>> 0, 0xfdc65198 >>> 0, 0xfdc15bb3 >>> 0, 0xfdbc2ce2 >>> 0,
	0xfdb6c206 >>> 0, 0xfdb117be >>> 0, 0xfdab2a63 >>> 0, 0xfda4f5fd >>> 0, 0xfd9e7640 >>> 0, 0xfd97a67a >>> 0, 0xfd908192 >>> 0, 0xfd8901f2 >>> 0,
	0xfd812182 >>> 0, 0xfd78d98e >>> 0, 0xfd7022bb >>> 0, 0xfd66f4ed >>> 0, 0xfd5d4732 >>> 0, 0xfd530f9c >>> 0, 0xfd48432b >>> 0, 0xfd3cd59a >>> 0,
	0xfd30b936 >>> 0, 0xfd23dea4 >>> 0, 0xfd16349e >>> 0, 0xfd07a7a3 >>> 0, 0xfcf8219b >>> 0, 0xfce7895b >>> 0, 0xfcd5c220 >>> 0, 0xfcc2aadb >>> 0,
	0xfcae1d5e >>> 0, 0xfc97ed4e >>> 0, 0xfc7fe6d4 >>> 0, 0xfc65ccf3 >>> 0, 0xfc495762 >>> 0, 0xfc2a2fc8 >>> 0, 0xfc07ee19 >>> 0, 0xfbe213c1 >>> 0,
	0xfbb8051a >>> 0, 0xfb890078 >>> 0, 0xfb5411a5 >>> 0, 0xfb180005 >>> 0, 0xfad33482 >>> 0, 0xfa839276 >>> 0, 0xfa263b32 >>> 0, 0xf9b72d1c >>> 0,
	0xf930a1a2 >>> 0, 0xf889f023 >>> 0, 0xf7b577d2 >>> 0, 0xf69c650c >>> 0, 0xf51530f0 >>> 0, 0xf2cb0e3c >>> 0, 0xeeefb15d >>> 0, 0xe6da6ecf >>> 0,
];

const go2jsRandWE = [
	Math.fround(2.0249555e-09), Math.fround(1.486674e-11), Math.fround(2.4409617e-11), Math.fround(3.1968806e-11), Math.fround(3.844677e-11), Math.fround(4.4228204e-11), Math.fround(4.9516443e-11), Math.fround(5.443359e-11),
	Math.fround(5.905944e-11), Math.fround(6.344942e-11), Math.fround(6.7643814e-11), Math.fround(7.1672945e-11), Math.fround(7.556032e-11), Math.fround(7.932458e-11), Math.fround(8.298079e-11), Math.fround(8.654132e-11),
	Math.fround(9.0016515e-11), Math.fround(9.3415074e-11), Math.fround(9.674443e-11), Math.fround(1.0001099e-10), Math.fround(1.03220314e-10), Math.fround(1.06377254e-10), Math.fround(1.09486115e-10), Math.fround(1.1255068e-10),
	Math.fround(1.1557435e-10), Math.fround(1.1856015e-10), Math.fround(1.2151083e-10), Math.fround(1.2442886e-10), Math.fround(1.2731648e-10), Math.fround(1.3017575e-10), Math.fround(1.3300853e-10), Math.fround(1.3581657e-10),
	Math.fround(1.3860142e-10), Math.fround(1.4136457e-10), Math.fround(1.4410738e-10), Math.fround(1.4683108e-10), Math.fround(1.4953687e-10), Math.fround(1.5222583e-10), Math.fround(1.54899e-10), Math.fround(1.5755733e-10),
	Math.fround(1.6020171e-10), Math.fround(1.6283301e-10), Math.fround(1.6545203e-10), Math.fround(1.6805951e-10), Math.fround(1.7065617e-10), Math.fround(1.732427e-10), Math.fround(1.7581973e-10), Math.fround(1.7838787e-10),
	Math.fround(1.8094774e-10), Math.fround(1.8349985e-10), Math.fround(1.8604476e-10), Math.fround(1.8858298e-10), Math.fround(1.9111498e-10), Math.fround(1.9364126e-10), Math.fround(1.9616223e-10), Math.fround(1.9867835e-10),
	Math.fround(2.0119004e-10), Math.fround(2.0369768e-10), Math.fround(2.0620168e-10), Math.fround(2.087024e-10), Math.fround(2.1120022e-10), Math.fround(2.136955e-10), Math.fround(2.1618855e-10), Math.fround(2.1867974e-10),
	Math.fround(2.2116936e-10), Math.fround(2.2365775e-10), Math.fround(2.261452e-10), Math.fround(2.2863202e-10), Math.fround(2.311185e-10), Math.fround(2.3360494e-10), Math.fround(2.360916e-10), Math.fround(2.3857874e-10),
	Math.fround(2.4106667e-10), Math.fround(2.4355562e-10), Math.fround(2.4604588e-10), Math.fround(2.485377e-10), Math.fround(2.5103128e-10), Math.fround(2.5352695e-10), Math.fround(2.560249e-10), Math.fround(2.585254e-10),
	Math.fround(2.6102867e-10), Math.fround(2.6353494e-10), Math.fround(2.6604446e-10), Math.fround(2.6855745e-10), Math.fround(2.7107416e-10), Math.fround(2.7359479e-10), Math.fround(2.761196e-10), Math.fround(2.7864877e-10),
	Math.fround(2.8118255e-10), Math.fround(2.8372119e-10), Math.fround(2.8626485e-10), Math.fround(2.888138e-10), Math.fround(2.9136826e-10), Math.fround(2.939284e-10), Math.fround(2.9649452e-10), Math.fround(2.9906677e-10),
	Math.fround(3.016454e-10), Math.fround(3.0423064e-10), Math.fround(3.0682268e-10), Math.fround(3.0942177e-10), Math.fround(3.1202813e-10), Math.fround(3.1464195e-10), Math.fround(3.1726352e-10), Math.fround(3.19893e-10),
	Math.fround(3.2253064e-10), Math.fround(3.251767e-10), Math.fround(3.2783135e-10), Math.fround(3.3049485e-10), Math.fround(3.3316744e-10), Math.fround(3.3584938e-10), Math.fround(3.3854083e-10), Math.fround(3.4124212e-10),
	Math.fround(3.4395342e-10), Math.fround(3.46675e-10), Math.fround(3.4940711e-10), Math.fround(3.5215003e-10), Math.fround(3.5490397e-10), Math.fround(3.5766917e-10), Math.fround(3.6044595e-10), Math.fround(3.6323455e-10),
	Math.fround(3.660352e-10), Math.fround(3.6884823e-10), Math.fround(3.7167386e-10), Math.fround(3.745124e-10), Math.fround(3.773641e-10), Math.fround(3.802293e-10), Math.fround(3.8310827e-10), Math.fround(3.860013e-10),
	Math.fround(3.8890866e-10), Math.fround(3.918307e-10), Math.fround(3.9476775e-10), Math.fround(3.9772008e-10), Math.fround(4.0068804e-10), Math.fround(4.0367196e-10), Math.fround(4.0667217e-10), Math.fround(4.09689e-10),
	Math.fround(4.1272286e-10), Math.fround(4.1577405e-10), Math.fround(4.1884296e-10), Math.fround(4.2192994e-10), Math.fround(4.250354e-10), Math.fround(4.281597e-10), Math.fround(4.313033e-10), Math.fround(4.3446652e-10),
	Math.fround(4.3764986e-10), Math.fround(4.408537e-10), Math.fround(4.4407847e-10), Math.fround(4.4732465e-10), Math.fround(4.5059267e-10), Math.fround(4.5388301e-10), Math.fround(4.571962e-10), Math.fround(4.6053267e-10),
	Math.fround(4.6389292e-10), Math.fround(4.6727755e-10), Math.fround(4.70687e-10), Math.fround(4.741219e-10), Math.fround(4.7758275e-10), Math.fround(4.810702e-10), Math.fround(4.845848e-10), Math.fround(4.8812715e-10),
	Math.fround(4.9169796e-10), Math.fround(4.9529775e-10), Math.fround(4.989273e-10), Math.fround(5.0258725e-10), Math.fround(5.0627835e-10), Math.fround(5.100013e-10), Math.fround(5.1375687e-10), Math.fround(5.1754584e-10),
	Math.fround(5.21369e-10), Math.fround(5.2522725e-10), Math.fround(5.2912136e-10), Math.fround(5.330522e-10), Math.fround(5.370208e-10), Math.fround(5.4102806e-10), Math.fround(5.45075e-10), Math.fround(5.491625e-10),
	Math.fround(5.532918e-10), Math.fround(5.5746385e-10), Math.fround(5.616799e-10), Math.fround(5.6594107e-10), Math.fround(5.7024857e-10), Math.fround(5.746037e-10), Math.fround(5.7900773e-10), Math.fround(5.834621e-10),
	Math.fround(5.8796823e-10), Math.fround(5.925276e-10), Math.fround(5.971417e-10), Math.fround(6.018122e-10), Math.fround(6.065408e-10), Math.fround(6.113292e-10), Math.fround(6.1617933e-10), Math.fround(6.2109295e-10),
	Math.fround(6.260722e-10), Math.fround(6.3111916e-10), Math.fround(6.3623595e-10), Math.fround(6.4142497e-10), Math.fround(6.4668854e-10), Math.fround(6.5202926e-10), Math.fround(6.5744976e-10), Math.fround(6.6295286e-10),
	Math.fround(6.6854156e-10), Math.fround(6.742188e-10), Math.fround(6.79988e-10), Math.fround(6.858526e-10), Math.fround(6.9181616e-10), Math.fround(6.978826e-10), Math.fround(7.04056e-10), Math.fround(7.103407e-10),
	Math.fround(7.167412e-10), Math.fround(7.2326256e-10), Math.fround(7.2990985e-10), Math.fround(7.366886e-10), Math.fround(7.4360473e-10), Math.fround(7.5066453e-10), Math.fround(7.5787476e-10), Math.fround(7.6524265e-10),
	Math.fround(7.7277595e-10), Math.fround(7.80483e-10), Math.fround(7.883728e-10), Math.fround(7.9645507e-10), Math.fround(8.047402e-10), Math.fround(8.1323964e-10), Math.fround(8.219657e-10), Math.fround(8.309319e-10),
	Math.fround(8.401528e-10), Math.fround(8.496445e-10), Math.fround(8.594247e-10), Math.fround(8.6951274e-10), Math.fround(8.799301e-10), Math.fround(8.9070046e-10), Math.fround(9.018503e-10), Math.fround(9.134092e-10),
	Math.fround(9.254101e-10), Math.fround(9.378904e-10), Math.fround(9.508923e-10), Math.fround(9.644638e-10), Math.fround(9.786603e-10), Math.fround(9.935448e-10), Math.fround(1.0091913e-09), Math.fround(1.025686e-09),
	Math.fround(1.0431306e-09), Math.fround(1.0616465e-09), Math.fround(1.08138e-09), Math.fround(1.1025096e-09), Math.fround(1.1252564e-09), Math.fround(1.1498986e-09), Math.fround(1.1767932e-09), Math.fround(1.206409e-09),
	Math.fround(1.2393786e-09), Math.fround(1.276585e-09), Math.fround(1.3193139e-09), Math.fround(1.3695435e-09), Math.fround(1.4305498e-09), Math.fround(1.508365e-09), Math.fround(1.6160854e-09), Math.fround(1.7921248e-09),
];

const go2jsRandFE = [
	Math.fround(1), Math.fround(0.9381437), Math.fround(0.90046996), Math.fround(0.87170434), Math.fround(0.8477855), Math.fround(0.8269933), Math.fround(0.8084217), Math.fround(0.7915276),
	Math.fround(0.77595687), Math.fround(0.7614634), Math.fround(0.7478686), Math.fround(0.7350381), Math.fround(0.72286767), Math.fround(0.71127474), Math.fround(0.70019263), Math.fround(0.6895665),
	Math.fround(0.67935055), Math.fround(0.6695063), Math.fround(0.66000086), Math.fround(0.65080583), Math.fround(0.6418967), Math.fround(0.63325197), Math.fround(0.6248527), Math.fround(0.6166822),
	Math.fround(0.60872537), Math.fround(0.60096896), Math.fround(0.5934009), Math.fround(0.58601034), Math.fround(0.5787874), Math.fround(0.57172304), Math.fround(0.5648092), Math.fround(0.5580383),
	Math.fround(0.5514034), Math.fround(0.5448982), Math.fround(0.5385169), Math.fround(0.53225386), Math.fround(0.5261042), Math.fround(0.52006316), Math.fround(0.5141264), Math.fround(0.50828975),
	Math.fround(0.5025495), Math.fround(0.496902), Math.fround(0.49134386), Math.fround(0.485872), Math.fround(0.48048335), Math.fround(0.4751752), Math.fround(0.46994483), Math.fround(0.46478975),
	Math.fround(0.45970762), Math.fround(0.45469615), Math.fround(0.44975325), Math.fround(0.44487688), Math.fround(0.44006512), Math.fround(0.43531612), Math.fround(0.43062815), Math.fround(0.42599955),
	Math.fround(0.42142874), Math.fround(0.4169142), Math.fround(0.41245446), Math.fround(0.40804818), Math.fround(0.403694), Math.fround(0.3993907), Math.fround(0.39513698), Math.fround(0.39093173),
	Math.fround(0.38677382), Math.fround(0.38266218), Math.fround(0.37859577), Math.fround(0.37457356), Math.fround(0.37059465), Math.fround(0.3666581), Math.fround(0.362763), Math.fround(0.35890847),
	Math.fround(0.35509375), Math.fround(0.351318), Math.fround(0.3475805), Math.fround(0.34388044), Math.fround(0.34021714), Math.fround(0.3365899), Math.fround(0.33299807), Math.fround(0.32944095),
	Math.fround(0.32591796), Math.fround(0.3224285), Math.fround(0.3189719), Math.fround(0.31554767), Math.fround(0.31215525), Math.fround(0.30879408), Math.fround(0.3054636), Math.fround(0.3021634),
	Math.fround(0.29889292), Math.fround(0.2956517), Math.fround(0.29243928), Math.fround(0.28925523), Math.fround(0.28609908), Math.fround(0.28297043), Math.fround(0.27986884), Math.fround(0.27679393),
	Math.fround(0.2737453), Math.fround(0.2707226), Math.fround(0.2677254), Math.fround(0.26475343), Math.fround(0.26180625), Math.fround(0.25888354), Math.fround(0.25598502), Math.fround(0.2531103),
	Math.fround(0.25025907), Math.fround(0.24743107), Math.fround(0.24462597), Math.fround(0.24184346), Math.fround(0.23908329), Math.fround(0.23634516), Math.fround(0.23362878), Math.fround(0.23093392),
	Math.fround(0.2282603), Math.fround(0.22560766), Math.fround(0.22297576), Math.fround(0.22036438), Math.fround(0.21777324), Math.fround(0.21520215), Math.fround(0.21265087), Math.fround(0.21011916),
	Math.fround(0.20760682), Math.fround(0.20511365), Math.fround(0.20263945), Math.fround(0.20018397), Math.fround(0.19774707), Math.fround(0.19532852), Math.fround(0.19292815), Math.fround(0.19054577),
	Math.fround(0.1881812), Math.fround(0.18583426), Math.fround(0.18350479), Math.fround(0.1811926), Math.fround(0.17889754), Math.fround(0.17661946), Math.fround(0.17435817), Math.fround(0.17211354),
	Math.fround(0.1698854), Math.fround(0.16767362), Math.fround(0.16547804), Math.fround(0.16329853), Math.fround(0.16113494), Math.fround(0.15898713), Math.fround(0.15685499), Math.fround(0.15473837),
	Math.fround(0.15263714), Math.fround(0.15055119), Math.fround(0.14848037), Math.fround(0.14642459), Math.fround(0.14438373), Math.fround(0.14235765), Math.fround(0.14034624), Math.fround(0.13834943),
	Math.fround(0.13636707), Math.fround(0.13439907), Math.fround(0.13244532), Math.fround(0.13050574), Math.fround(0.1285802), Math.fround(0.12666863), Math.fround(0.12477092), Math.fround(0.12288698),
	Math.fround(0.12101672), Math.fround(0.119160056), Math.fround(0.1173169), Math.fround(0.115487166), Math.fround(0.11367077), Math.fround(0.11186763), Math.fround(0.11007768), Math.fround(0.10830083),
	Math.fround(0.10653701), Math.fround(0.10478614), Math.fround(0.10304816), Math.fround(0.101323), Math.fround(0.09961058), Math.fround(0.09791085), Math.fround(0.09622374), Math.fround(0.09454919),
	Math.fround(0.09288713), Math.fround(0.091237515), Math.fround(0.08960028), Math.fround(0.087975375), Math.fround(0.08636274), Math.fround(0.08476233), Math.fround(0.083174095), Math.fround(0.081597984),
	Math.fround(0.08003395), Math.fround(0.07848195), Math.fround(0.076941945), Math.fround(0.07541389), Math.fround(0.07389775), Math.fround(0.072393484), Math.fround(0.07090106), Math.fround(0.069420435),
	Math.fround(0.06795159), Math.fround(0.066494495), Math.fround(0.06504912), Math.fround(0.063615434), Math.fround(0.062193416), Math.fround(0.060783047), Math.fround(0.059384305), Math.fround(0.057997175),
	Math.fround(0.05662164), Math.fround(0.05525769), Math.fround(0.053905312), Math.fround(0.052564494), Math.fround(0.051235236), Math.fround(0.049917534), Math.fround(0.048611384), Math.fround(0.047316793),
	Math.fround(0.046033762), Math.fround(0.0447623), Math.fround(0.043502413), Math.fround(0.042254124), Math.fround(0.041017443), Math.fround(0.039792392), Math.fround(0.038578995), Math.fround(0.037377283),
	Math.fround(0.036187284), Math.fround(0.035009038), Math.fround(0.033842582), Math.fround(0.032687962), Math.fround(0.031545233), Math.fround(0.030414443), Math.fround(0.02929566), Math.fround(0.02818895),
	Math.fround(0.027094385), Math.fround(0.026012046), Math.fround(0.024942026), Math.fround(0.023884421), Math.fround(0.022839336), Math.fround(0.021806888), Math.fround(0.020787204), Math.fround(0.019780423),
	Math.fround(0.0187867), Math.fround(0.0178062), Math.fround(0.016839107), Math.fround(0.015885621), Math.fround(0.014945968), Math.fround(0.014020392), Math.fround(0.013109165), Math.fround(0.012212592),
	Math.fround(0.011331013), Math.fround(0.01046481), Math.fround(0.009614414), Math.fround(0.008780315), Math.fround(0.007963077), Math.fround(0.0071633533), Math.fround(0.006381906), Math.fround(0.0056196423),
	Math.fround(0.0048776558), Math.fround(0.004157295), Math.fround(0.0034602648), Math.fround(0.0027887989), Math.fround(0.0021459677), Math.fround(0.0015362998), Math.fround(0.0009672693), Math.fround(0.00045413437),
];

const go2jsRandKN = [
	0x76ad2212 >>> 0, 0x0 >>> 0, 0x600f1b53 >>> 0, 0x6ce447a6 >>> 0, 0x725b46a2 >>> 0, 0x7560051d >>> 0, 0x774921eb >>> 0, 0x789a25bd >>> 0,
	0x799045c3 >>> 0, 0x7a4bce5d >>> 0, 0x7adf629f >>> 0, 0x7b5682a6 >>> 0, 0x7bb8a8c6 >>> 0, 0x7c0ae722 >>> 0, 0x7c50cce7 >>> 0, 0x7c8cec5b >>> 0,
	0x7cc12cd6 >>> 0, 0x7ceefed2 >>> 0, 0x7d177e0b >>> 0, 0x7d3b8883 >>> 0, 0x7d5bce6c >>> 0, 0x7d78dd64 >>> 0, 0x7d932886 >>> 0, 0x7dab0e57 >>> 0,
	0x7dc0dd30 >>> 0, 0x7dd4d688 >>> 0, 0x7de73185 >>> 0, 0x7df81cea >>> 0, 0x7e07c0a3 >>> 0, 0x7e163efa >>> 0, 0x7e23b587 >>> 0, 0x7e303dfd >>> 0,
	0x7e3beec2 >>> 0, 0x7e46db77 >>> 0, 0x7e51155d >>> 0, 0x7e5aabb3 >>> 0, 0x7e63abf7 >>> 0, 0x7e6c222c >>> 0, 0x7e741906 >>> 0, 0x7e7b9a18 >>> 0,
	0x7e82adfa >>> 0, 0x7e895c63 >>> 0, 0x7e8fac4b >>> 0, 0x7e95a3fb >>> 0, 0x7e9b4924 >>> 0, 0x7ea0a0ef >>> 0, 0x7ea5b00d >>> 0, 0x7eaa7ac3 >>> 0,
	0x7eaf04f3 >>> 0, 0x7eb3522a >>> 0, 0x7eb765a5 >>> 0, 0x7ebb4259 >>> 0, 0x7ebeeafd >>> 0, 0x7ec2620a >>> 0, 0x7ec5a9c4 >>> 0, 0x7ec8c441 >>> 0,
	0x7ecbb365 >>> 0, 0x7ece78ed >>> 0, 0x7ed11671 >>> 0, 0x7ed38d62 >>> 0, 0x7ed5df12 >>> 0, 0x7ed80cb4 >>> 0, 0x7eda175c >>> 0, 0x7edc0005 >>> 0,
	0x7eddc78e >>> 0, 0x7edf6ebf >>> 0, 0x7ee0f647 >>> 0, 0x7ee25ebe >>> 0, 0x7ee3a8a9 >>> 0, 0x7ee4d473 >>> 0, 0x7ee5e276 >>> 0, 0x7ee6d2f5 >>> 0,
	0x7ee7a620 >>> 0, 0x7ee85c10 >>> 0, 0x7ee8f4cd >>> 0, 0x7ee97047 >>> 0, 0x7ee9ce59 >>> 0, 0x7eea0eca >>> 0, 0x7eea3147 >>> 0, 0x7eea3568 >>> 0,
	0x7eea1aab >>> 0, 0x7ee9e071 >>> 0, 0x7ee98602 >>> 0, 0x7ee90a88 >>> 0, 0x7ee86d08 >>> 0, 0x7ee7ac6a >>> 0, 0x7ee6c769 >>> 0, 0x7ee5bc9c >>> 0,
	0x7ee48a67 >>> 0, 0x7ee32efc >>> 0, 0x7ee1a857 >>> 0, 0x7edff42f >>> 0, 0x7ede0ffa >>> 0, 0x7edbf8d9 >>> 0, 0x7ed9ab94 >>> 0, 0x7ed7248d >>> 0,
	0x7ed45fae >>> 0, 0x7ed1585c >>> 0, 0x7ece095f >>> 0, 0x7eca6ccb >>> 0, 0x7ec67be2 >>> 0, 0x7ec22eee >>> 0, 0x7ebd7d1a >>> 0, 0x7eb85c35 >>> 0,
	0x7eb2c075 >>> 0, 0x7eac9c20 >>> 0, 0x7ea5df27 >>> 0, 0x7e9e769f >>> 0, 0x7e964c16 >>> 0, 0x7e8d44ba >>> 0, 0x7e834033 >>> 0, 0x7e781728 >>> 0,
	0x7e6b9933 >>> 0, 0x7e5d8a1a >>> 0, 0x7e4d9ded >>> 0, 0x7e3b737a >>> 0, 0x7e268c2f >>> 0, 0x7e0e3ff5 >>> 0, 0x7df1aa5d >>> 0, 0x7dcf8c72 >>> 0,
	0x7da61a1e >>> 0, 0x7d72a0fb >>> 0, 0x7d30e097 >>> 0, 0x7cd9b4ab >>> 0, 0x7c600f1a >>> 0, 0x7ba90bdc >>> 0, 0x7a722176 >>> 0, 0x77d664e5 >>> 0,
];

const go2jsRandWN = [
	Math.fround(1.7290405e-09), Math.fround(1.2680929e-10), Math.fround(1.6897518e-10), Math.fround(1.9862688e-10), Math.fround(2.2232431e-10), Math.fround(2.4244937e-10), Math.fround(2.601613e-10), Math.fround(2.7611988e-10),
	Math.fround(2.9073963e-10), Math.fround(3.042997e-10), Math.fround(3.1699796e-10), Math.fround(3.289802e-10), Math.fround(3.4035738e-10), Math.fround(3.5121603e-10), Math.fround(3.616251e-10), Math.fround(3.7164058e-10),
	Math.fround(3.8130857e-10), Math.fround(3.9066758e-10), Math.fround(3.9975012e-10), Math.fround(4.08584e-10), Math.fround(4.1719309e-10), Math.fround(4.2559822e-10), Math.fround(4.338176e-10), Math.fround(4.418672e-10),
	Math.fround(4.497613e-10), Math.fround(4.5751258e-10), Math.fround(4.651324e-10), Math.fround(4.7263105e-10), Math.fround(4.8001775e-10), Math.fround(4.87301e-10), Math.fround(4.944885e-10), Math.fround(5.015873e-10),
	Math.fround(5.0860405e-10), Math.fround(5.155446e-10), Math.fround(5.2241467e-10), Math.fround(5.2921934e-10), Math.fround(5.359635e-10), Math.fround(5.426517e-10), Math.fround(5.4928817e-10), Math.fround(5.5587696e-10),
	Math.fround(5.624219e-10), Math.fround(5.6892646e-10), Math.fround(5.753941e-10), Math.fround(5.818282e-10), Math.fround(5.882317e-10), Math.fround(5.946077e-10), Math.fround(6.00959e-10), Math.fround(6.072884e-10),
	Math.fround(6.135985e-10), Math.fround(6.19892e-10), Math.fround(6.2617134e-10), Math.fround(6.3243905e-10), Math.fround(6.386974e-10), Math.fround(6.449488e-10), Math.fround(6.511956e-10), Math.fround(6.5744005e-10),
	Math.fround(6.6368433e-10), Math.fround(6.699307e-10), Math.fround(6.7618144e-10), Math.fround(6.824387e-10), Math.fround(6.8870465e-10), Math.fround(6.949815e-10), Math.fround(7.012715e-10), Math.fround(7.075768e-10),
	Math.fround(7.1389966e-10), Math.fround(7.202424e-10), Math.fround(7.266073e-10), Math.fround(7.329966e-10), Math.fround(7.394128e-10), Math.fround(7.4585826e-10), Math.fround(7.5233547e-10), Math.fround(7.58847e-10),
	Math.fround(7.653954e-10), Math.fround(7.719835e-10), Math.fround(7.7861395e-10), Math.fround(7.852897e-10), Math.fround(7.920138e-10), Math.fround(7.987892e-10), Math.fround(8.0561924e-10), Math.fround(8.125073e-10),
	Math.fround(8.194569e-10), Math.fround(8.2647167e-10), Math.fround(8.3355556e-10), Math.fround(8.407127e-10), Math.fround(8.479473e-10), Math.fround(8.55264e-10), Math.fround(8.6266755e-10), Math.fround(8.7016316e-10),
	Math.fround(8.777562e-10), Math.fround(8.8545243e-10), Math.fround(8.932582e-10), Math.fround(9.0117996e-10), Math.fround(9.09225e-10), Math.fround(9.174008e-10), Math.fround(9.2571584e-10), Math.fround(9.341788e-10),
	Math.fround(9.427997e-10), Math.fround(9.515889e-10), Math.fround(9.605579e-10), Math.fround(9.697193e-10), Math.fround(9.790869e-10), Math.fround(9.88676e-10), Math.fround(9.985036e-10), Math.fround(1.0085882e-09),
	Math.fround(1.0189509e-09), Math.fround(1.0296151e-09), Math.fround(1.0406069e-09), Math.fround(1.0519566e-09), Math.fround(1.063698e-09), Math.fround(1.0758702e-09), Math.fround(1.0885183e-09), Math.fround(1.1016947e-09),
	Math.fround(1.1154611e-09), Math.fround(1.1298902e-09), Math.fround(1.1450696e-09), Math.fround(1.1611052e-09), Math.fround(1.1781276e-09), Math.fround(1.1962995e-09), Math.fround(1.2158287e-09), Math.fround(1.2369856e-09),
	Math.fround(1.2601323e-09), Math.fround(1.2857697e-09), Math.fround(1.3146202e-09), Math.fround(1.347784e-09), Math.fround(1.3870636e-09), Math.fround(1.4357403e-09), Math.fround(1.5008659e-09), Math.fround(1.6030948e-09),
];

const go2jsRandFN = [
	Math.fround(1), Math.fround(0.9635997), Math.fround(0.9362827), Math.fround(0.9130436), Math.fround(0.89228165), Math.fround(0.87324303), Math.fround(0.8555006), Math.fround(0.8387836),
	Math.fround(0.8229072), Math.fround(0.8077383), Math.fround(0.793177), Math.fround(0.7791461), Math.fround(0.7655842), Math.fround(0.7524416), Math.fround(0.73967725), Math.fround(0.7272569),
	Math.fround(0.7151515), Math.fround(0.7033361), Math.fround(0.69178915), Math.fround(0.68049186), Math.fround(0.6694277), Math.fround(0.658582), Math.fround(0.6479418), Math.fround(0.63749546),
	Math.fround(0.6272325), Math.fround(0.6171434), Math.fround(0.6072195), Math.fround(0.5974532), Math.fround(0.58783704), Math.fround(0.5783647), Math.fround(0.56903), Math.fround(0.5598274),
	Math.fround(0.5507518), Math.fround(0.54179835), Math.fround(0.5329627), Math.fround(0.52424055), Math.fround(0.5156282), Math.fround(0.50712204), Math.fround(0.49871865), Math.fround(0.49041483),
	Math.fround(0.48220766), Math.fround(0.4740943), Math.fround(0.46607214), Math.fround(0.4581387), Math.fround(0.45029163), Math.fround(0.44252872), Math.fround(0.43484783), Math.fround(0.427247),
	Math.fround(0.41972435), Math.fround(0.41227803), Math.fround(0.40490642), Math.fround(0.39760786), Math.fround(0.3903808), Math.fround(0.3832238), Math.fround(0.37613547), Math.fround(0.36911446),
	Math.fround(0.3621595), Math.fround(0.35526937), Math.fround(0.34844297), Math.fround(0.34167916), Math.fround(0.33497685), Math.fround(0.3283351), Math.fround(0.3217529), Math.fround(0.3152294),
	Math.fround(0.30876362), Math.fround(0.30235484), Math.fround(0.29600215), Math.fround(0.28970486), Math.fround(0.2834622), Math.fround(0.2772735), Math.fround(0.27113807), Math.fround(0.2650553),
	Math.fround(0.25902456), Math.fround(0.2530453), Math.fround(0.24711695), Math.fround(0.241239), Math.fround(0.23541094), Math.fround(0.22963232), Math.fround(0.2239027), Math.fround(0.21822165),
	Math.fround(0.21258877), Math.fround(0.20700371), Math.fround(0.20146611), Math.fround(0.19597565), Math.fround(0.19053204), Math.fround(0.18513499), Math.fround(0.17978427), Math.fround(0.17447963),
	Math.fround(0.1692209), Math.fround(0.16400786), Math.fround(0.15884037), Math.fround(0.15371831), Math.fround(0.14864157), Math.fround(0.14361008), Math.fround(0.13862377), Math.fround(0.13368265),
	Math.fround(0.12878671), Math.fround(0.12393598), Math.fround(0.119130544), Math.fround(0.11437051), Math.fround(0.10965602), Math.fround(0.104987256), Math.fround(0.10036444), Math.fround(0.095787846),
	Math.fround(0.0912578), Math.fround(0.08677467), Math.fround(0.0823389), Math.fround(0.077950984), Math.fround(0.073611505), Math.fround(0.06932112), Math.fround(0.06508058), Math.fround(0.06089077),
	Math.fround(0.056752663), Math.fround(0.0526674), Math.fround(0.048636295), Math.fround(0.044660863), Math.fround(0.040742867), Math.fround(0.03688439), Math.fround(0.033087887), Math.fround(0.029356318),
	Math.fround(0.025693292), Math.fround(0.022103304), Math.fround(0.018592102), Math.fround(0.015167298), Math.fround(0.011839478), Math.fround(0.008624485), Math.fround(0.005548995), Math.fround(0.0026696292),
];

// go2jsRandExpFloat64Of draws an exponentially distributed number from the
// source it is given. The table splits the range into strips: a draw inside the
// simple part of a strip is answered at once, while the rare draws at the edge
// are measured against the tail and tried again when they do not fit.
function go2jsRandExpFloat64Of(boxed) {
	// A draw that lands in the edge of a strip and misses the curve is thrown
	// away and made again; falling off the end of the function used to hand
	// back undefined instead, in about one call in a hundred.
	for (;;) {
		const j = go2jsRandSourceUint32(boxed);
		const i = j & 0xff;
		const x = j * go2jsRandWE[i];

		if (j < go2jsRandKE[i]) {
			return x;
		}

		if (i === 0) {
			return 7.69711747013104972 - Math.log(go2jsRandFloat64Of(boxed));
		}

		const slope = Math.fround(go2jsRandFE[i - 1] - go2jsRandFE[i]);
		const step = Math.fround(Math.fround(go2jsRandFloat64Of(boxed)) * slope);

		if (Math.fround(go2jsRandFE[i] + step) < Math.fround(Math.exp(-x))) {
			return x;
		}
	}
}

// go2jsRandNormFloat64Of draws a normally distributed number from the source
// it is given, using the same strip-by-strip method the exponential draw uses.
function go2jsRandNormFloat64Of(boxed) {
	for (;;) {
		const j = go2jsRandSourceUint32(boxed) | 0;
		const i = j & 0x7f;
		let x = j * go2jsRandWN[i];
		const magnitude = j < 0 ? Math.abs(j) : j;

		if (magnitude < go2jsRandKN[i]) {
			return x;
		}

		if (i === 0) {
			for (;;) {
				x = -Math.log(go2jsRandFloat64Of(boxed)) * (1 / 3.442619855899);
				const y = -Math.log(go2jsRandFloat64Of(boxed));

				if (y + y >= x * x) {
					break;
				}
			}

			return j > 0 ? 3.442619855899 + x : -3.442619855899 - x;
		}

		const slope = Math.fround(go2jsRandFN[i - 1] - go2jsRandFN[i]);
		const step = Math.fround(Math.fround(go2jsRandFloat64Of(boxed)) * slope);

		if (Math.fround(go2jsRandFN[i] + step) < Math.fround(Math.exp(-0.5 * x * x))) {
			return x;
		}
	}
	
}
	`
}

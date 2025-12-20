#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum PaymentMethod {
    Cash,
    CashOnDelivery,
    BankTransfer,
    OneTimeCardPayment(OneTimeCard),
    InstalmentsOnCard(InstallmentCard),
    DigitalWallet,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum Issuer {
    BankyBank,
    OopsBank,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum InstallmentCard {
    PassportCard(Issuer),
    MainCard(Issuer),
    EspressoCard,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum OneTimeCard {
    PassportCard,
    MainCard,
    EspressoCard,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum Retailer {
    BoxClub,
    CheapyMart,
    ShadyShop,
}
